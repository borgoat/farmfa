package session_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/borgoat/farmfa/session"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	DynamoTestTableName = "test-table"
)

// dynamoStore starts one dynamodb-local container, shared by all tests in the package.
var dynamoStore = sync.OnceValues(func() (session.Store, error) {
	ctx := context.Background()

	ctr, err := testcontainers.Run(ctx, "docker.io/amazon/dynamodb-local",
		testcontainers.WithExposedPorts("8000/tcp"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("8000/tcp")),
	)
	if err != nil {
		return nil, err
	}

	endpoint, err := ctr.PortEndpoint(ctx, "8000/tcp", "http")
	if err != nil {
		return nil, err
	}

	ddbClient := dynamodb.New(dynamodb.Options{
		BaseEndpoint: aws.String(endpoint),
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("dummy", "dummy", ""),
	})

	if err := createTestTable(ctx, ddbClient); err != nil {
		return nil, err
	}

	return session.NewDynamoDbStore(ddbClient, DynamoTestTableName), nil
})

// testDynamoStore skips the test when Docker is unavailable.
func testDynamoStore(t *testing.T) session.Store {
	testcontainers.SkipIfProviderIsNotHealthy(t)
	store, err := dynamoStore()
	require.NoError(t, err)
	return store
}

func createTestTable(ctx context.Context, client *dynamodb.Client) error {
	_, err := client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(DynamoTestTableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("PK"),
				KeyType:       types.KeyTypeHash,
			},
			{
				AttributeName: aws.String("SK"),
				KeyType:       types.KeyTypeRange,
			},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	if err != nil {
		return err
	}

	w := dynamodb.NewTableExistsWaiter(client)
	return w.Wait(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(DynamoTestTableName)}, time.Minute)
}

func TestDynamoDb_CreateSession(t *testing.T) {
	genericOracleCreateSesssion(t, testDynamoStore(t))
}

func TestDynamoDb_AddToc_valid(t *testing.T) {
	genericOracleAddToc_valid(t, testDynamoStore(t))
}

func TestDynamoDb_AddToc_empty(t *testing.T) {
	genericOracleAddToc_empty(t, testDynamoStore(t))
}

func TestDynamoDb_AddToc_notEncrypted(t *testing.T) {
	genericOracleAddToc_notEncrypted(t, testDynamoStore(t))
}

func TestDynamoDb_AddToc_alreadyExists(t *testing.T) {
	genericOracleAddToc_alreadyExists(t, testDynamoStore(t))
}

func TestDynamoDb_GenerateTOTP(t *testing.T) {
	genericOracleGenerateTOTP(t, testDynamoStore(t))
}

func TestDynamoDb_EndToEnd(t *testing.T) {
	genericOracleEndToEnd(t, testDynamoStore(t))
}

func TestDynamoDb_TTL(t *testing.T) {
	genericOracleTTL(t, testDynamoStore(t))
}

func TestDynamoDb_Timeout(t *testing.T) {
	genericOracleTimeout(t, testDynamoStore(t))
}

func TestDynamoDb_UnknownSession(t *testing.T) {
	genericOracleUnknownSession(t, testDynamoStore(t))
}

func TestDynamoDb_FiltersTocs(t *testing.T) {
	genericOracleFiltersTocs(t, testDynamoStore(t))
}

func TestDynamoDb_TocsProvided(t *testing.T) {
	genericOracleTocsProvided(t, testDynamoStore(t))
}

func TestDynamoDb_WrongKek(t *testing.T) {
	genericOracleWrongKek(t, testDynamoStore(t))
}

func TestDynamoDb_RejectsForgedTocs(t *testing.T) {
	genericOracleRejectsForgedTocs(t, testDynamoStore(t))
}

func TestDynamoDb_RejectsInvalidTocZero(t *testing.T) {
	genericOracleRejectsInvalidTocZero(t, testDynamoStore(t))
}
