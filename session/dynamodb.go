package session

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/expression"
	ddb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"golang.org/x/crypto/blake2b"

	"github.com/borgoat/farmfa/api"
)

var (
	exprKeyPk = expression.Key("PK")
	exprKeySk = expression.Key("SK")
)

type dynamoItem struct {
	PK         string
	SK         string
	RecordType string
	// ExpiresAtEpoch is the table's TTL attribute, so DynamoDB eventually deletes expired sessions.
	// TTL deletion is lazy: the Oracle checks expiry itself.
	ExpiresAtEpoch int64
}

type dynamoSession struct {
	dynamoItem
	*api.Session
}

type dynamoEncryptedString struct {
	dynamoItem
	EncryptedValue string
}

type dynamoEncryptedBytes struct {
	dynamoItem
	EncryptedValue []byte
}

type DDBGetItemApi interface {
	GetItem(ctx context.Context, params *ddb.GetItemInput, optFns ...func(*ddb.Options)) (*ddb.GetItemOutput, error)
}

type DDBQueryApi interface {
	Query(ctx context.Context, params *ddb.QueryInput, optFns ...func(*ddb.Options)) (*ddb.QueryOutput, error)
}

type DDBUpdateItemApi interface {
	UpdateItem(ctx context.Context, params *ddb.UpdateItemInput, optFns ...func(*ddb.Options)) (*ddb.UpdateItemOutput, error)
}

type DDBTransactWriteItemsApi interface {
	TransactWriteItems(ctx context.Context, params *ddb.TransactWriteItemsInput, optFns ...func(*ddb.Options)) (*ddb.TransactWriteItemsOutput, error)
}

type DDBClient interface {
	DDBGetItemApi
	DDBQueryApi
	DDBUpdateItemApi
	DDBTransactWriteItemsApi
}

type DynamoDbStore struct {
	client DDBClient
	table  string
}

func NewDynamoDbStore(client DDBClient, table string) Store {
	return &DynamoDbStore{
		client: client,
		table:  table,
	}
}

func prepareTocRecord(sessionId, encryptedToc string, expiresAt time.Time) (map[string]types.AttributeValue, error) {
	h, err := blake2b.New256(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create hash function: %w", err)
	}
	h.Write([]byte(encryptedToc))

	tocItem, err := attributevalue.MarshalMap(&dynamoEncryptedString{
		dynamoItem{
			PK:             sessionPk(sessionId),
			SK:             fmt.Sprintf("TOC#%s", base64.StdEncoding.EncodeToString(h.Sum(nil))),
			RecordType:     "Toc",
			ExpiresAtEpoch: expiresAt.Unix(),
		},
		encryptedToc,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal toc: %w", err)
	}
	return tocItem, nil
}

func checkUniquePrimaryKey() (expression.Expression, error) {
	noPk := expression.Name("PK").AttributeNotExists()
	noSk := expression.Name("SK").AttributeNotExists()
	return expression.NewBuilder().WithCondition(noPk.And(noSk)).Build()
}

func sessionPk(id string) string {
	return fmt.Sprintf("SESSION#%s", id)
}

func sessionKey(id, sk string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: sessionPk(id)},
		"SK": &types.AttributeValueMemberS{Value: sk},
	}
}

// failedConditions reports which items of a cancelled transaction failed their condition check.
func failedConditions(err error) []bool {
	var tce *types.TransactionCanceledException
	if !errors.As(err, &tce) {
		return nil
	}
	failed := make([]bool, len(tce.CancellationReasons))
	for i, r := range tce.CancellationReasons {
		failed[i] = aws.ToString(r.Code) == "ConditionalCheckFailed"
	}
	return failed
}

func (d *DynamoDbStore) getTableName() *string {
	return aws.String(d.table)
}

func (d *DynamoDbStore) CreateSession(ctx context.Context, session *api.Session, encryptedTEK []byte, encryptedTocZero string) error {
	sessionItem, err := attributevalue.MarshalMap(&dynamoSession{
		dynamoItem{
			PK:             sessionPk(session.Id),
			SK:             "SESSION",
			RecordType:     "Session",
			ExpiresAtEpoch: session.ExpiresAt.Unix(),
		},
		session,
	})
	if err != nil {
		return fmt.Errorf("failed to create session object: %w", err)
	}

	tocZeroItem, err := prepareTocRecord(session.Id, encryptedTocZero, session.ExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to prepare toc zero: %w", err)
	}

	tekItem, err := attributevalue.MarshalMap(&dynamoEncryptedBytes{
		dynamoItem{
			PK:             sessionPk(session.Id),
			SK:             "TEK",
			RecordType:     "TEK",
			ExpiresAtEpoch: session.ExpiresAt.Unix(),
		},
		encryptedTEK,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal TEK: %w", err)
	}

	expr, err := checkUniquePrimaryKey()
	if err != nil {
		return fmt.Errorf("failed to build condition: %w", err)
	}

	_, err = d.client.TransactWriteItems(ctx, &ddb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{
				Put: &types.Put{
					Item:                     sessionItem,
					TableName:                d.getTableName(),
					ExpressionAttributeNames: expr.Names(),
					ConditionExpression:      expr.Condition(),
				},
			},
			{
				Put: &types.Put{
					Item:      tocZeroItem,
					TableName: d.getTableName(),
				},
			},
			{
				Put: &types.Put{
					Item:      tekItem,
					TableName: d.getTableName(),
				},
			},
		},
	})
	if failed := failedConditions(err); len(failed) > 0 && failed[0] {
		return ErrSessionAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("failed to write to dynamo: %w", err)
	}

	return nil
}

func (d *DynamoDbStore) GetSession(ctx context.Context, id string) (*api.Session, error) {
	resp, err := d.client.GetItem(ctx, &ddb.GetItemInput{
		Key:            sessionKey(id, "SESSION"),
		TableName:      d.getTableName(),
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve session: %w", err)
	}
	if len(resp.Item) == 0 {
		return nil, ErrSessionNotFound
	}

	var sessionItem dynamoSession
	err = attributevalue.UnmarshalMap(resp.Item, &sessionItem)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return sessionItem.Session, nil
}

func (d *DynamoDbStore) UpdateExpiresAt(ctx context.Context, id string, expiresAt time.Time) error {
	expr, err := expression.NewBuilder().
		WithUpdate(expression.Set(expression.Name("ExpiresAt"), expression.Value(expiresAt))).
		WithCondition(expression.Name("PK").AttributeExists()).
		Build()
	if err != nil {
		return fmt.Errorf("failed to build update: %w", err)
	}

	_, err = d.client.UpdateItem(ctx, &ddb.UpdateItemInput{
		TableName:                 d.getTableName(),
		Key:                       sessionKey(id, "SESSION"),
		UpdateExpression:          expr.Update(),
		ConditionExpression:       expr.Condition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	var ccf *types.ConditionalCheckFailedException
	if errors.As(err, &ccf) {
		return ErrSessionNotFound
	}
	if err != nil {
		return fmt.Errorf("failed to update session expiry: %w", err)
	}

	return nil
}

// AddEncryptedToc writes the Toc and increments the session's TocsProvided in one transaction,
// which fails if the session does not exist.
func (d *DynamoDbStore) AddEncryptedToc(ctx context.Context, id string, encryptedToc string, expiresAt time.Time) error {
	encryptedTocItem, err := prepareTocRecord(id, encryptedToc, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to prepare toc: %w", err)
	}

	uniqueToc, err := checkUniquePrimaryKey()
	if err != nil {
		return fmt.Errorf("failed to build condition: %w", err)
	}

	increment, err := expression.NewBuilder().
		WithUpdate(expression.Add(expression.Name("TocsProvided"), expression.Value(1))).
		WithCondition(expression.Name("PK").AttributeExists()).
		Build()
	if err != nil {
		return fmt.Errorf("failed to build update: %w", err)
	}

	_, err = d.client.TransactWriteItems(ctx, &ddb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{
				Put: &types.Put{
					Item:                     encryptedTocItem,
					TableName:                d.getTableName(),
					ConditionExpression:      uniqueToc.Condition(),
					ExpressionAttributeNames: uniqueToc.Names(),
				},
			},
			{
				Update: &types.Update{
					Key:                       sessionKey(id, "SESSION"),
					TableName:                 d.getTableName(),
					UpdateExpression:          increment.Update(),
					ConditionExpression:       increment.Condition(),
					ExpressionAttributeNames:  increment.Names(),
					ExpressionAttributeValues: increment.Values(),
				},
			},
		},
	})
	if failed := failedConditions(err); len(failed) == 2 {
		switch {
		case failed[1]:
			return ErrSessionNotFound
		case failed[0]:
			return ErrTocAlreadyExists
		}
	}
	if err != nil {
		return fmt.Errorf("failed to add toc: %w", err)
	}

	return nil
}

func (d *DynamoDbStore) GetEncryptedTocs(ctx context.Context, id string) ([]string, error) {
	pkBySession := expression.KeyEqual(exprKeyPk, expression.Value(sessionPk(id)))
	skTypeToc := expression.KeyBeginsWith(exprKeySk, "TOC#")
	expr, err := expression.NewBuilder().WithKeyCondition(expression.KeyAnd(pkBySession, skTypeToc)).Build()
	if err != nil {
		return nil, fmt.Errorf("failed to build condition: %w", err)
	}

	resp, err := d.client.Query(ctx, &ddb.QueryInput{
		TableName:                 d.getTableName(),
		ConsistentRead:            aws.Bool(true),
		KeyConditionExpression:    expr.KeyCondition(),
		ExpressionAttributeNames:  expr.Names(),
		ExpressionAttributeValues: expr.Values(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve encrypted tocs: %w", err)
	}

	tocs := make([]string, len(resp.Items))

	for i, item := range resp.Items {
		var tocItem dynamoEncryptedString
		err = attributevalue.UnmarshalMap(item, &tocItem)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal toc: %w", err)
		}
		tocs[i] = tocItem.EncryptedValue
	}

	return tocs, nil
}

func (d *DynamoDbStore) GetTEK(ctx context.Context, id string) ([]byte, error) {
	resp, err := d.client.GetItem(ctx, &ddb.GetItemInput{
		TableName:      d.getTableName(),
		ConsistentRead: aws.Bool(true),
		Key:            sessionKey(id, "TEK"),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve tek: %w", err)
	}
	if len(resp.Item) == 0 {
		return nil, ErrSessionNotFound
	}

	var tekItem dynamoEncryptedBytes
	err = attributevalue.UnmarshalMap(resp.Item, &tekItem)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarhsal tek: %w", err)
	}

	return tekItem.EncryptedValue, nil
}

// GarbageCollect is a no-op: the table's TTL deletes expired items.
func (d *DynamoDbStore) GarbageCollect(func(session *api.Session) bool) {}
