package main

import (
	"context"
	"fmt"
	"os"

	"github.com/borgoat/farmfa/server"
	"github.com/borgoat/farmfa/session"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	ddb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

var adapter = func() *httpadapter.HandlerAdapterV2 {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(fmt.Errorf("failed to get AWS SDK config: %w", err))
	}

	store := session.NewDynamoDbStore(ddb.NewFromConfig(cfg), os.Getenv("FARMFA_DYNAMODB_TABLE"))
	handler, err := server.Handler(session.NewOracle(store))
	if err != nil {
		panic(err)
	}

	return httpadapter.NewV2(handler)
}()

func HandleRequest(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	return adapter.ProxyWithContext(ctx, event)
}

func main() {
	lambda.Start(HandleRequest)
}
