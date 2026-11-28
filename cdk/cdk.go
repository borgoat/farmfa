package main

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigatewayv2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsapigatewayv2integrations"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsdynamodb"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslogs"
	lambdago "github.com/aws/aws-cdk-go/awscdklambdagoalpha/v2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

type CdkStackProps struct {
	awscdk.StackProps
}

func NewCdkStack(scope constructs.Construct, id string, props *CdkStackProps) awscdk.Stack {
	var sprops awscdk.StackProps
	if props != nil {
		sprops = props.StackProps
	}
	stack := awscdk.NewStack(scope, &id, &sprops)

	table := awsdynamodb.NewTable(stack, jsii.String("Table"), &awsdynamodb.TableProps{
		BillingMode: awsdynamodb.BillingMode_PAY_PER_REQUEST,
		PartitionKey: &awsdynamodb.Attribute{
			Name: jsii.String("PK"),
			Type: awsdynamodb.AttributeType_STRING,
		},
		SortKey: &awsdynamodb.Attribute{
			Name: jsii.String("SK"),
			Type: awsdynamodb.AttributeType_STRING,
		},
		TimeToLiveAttribute: jsii.String("ExpiresAtEpoch"),
	})

	fn := lambdago.NewGoFunction(stack, jsii.String("ApiLambda"), &lambdago.GoFunctionProps{
		// Relative to this module: the CDK app runs from cdk/, the Lambda builds from the root module.
		Entry: jsii.String("../lambda"),
		Environment: &map[string]*string{
			"FARMFA_DYNAMODB_TABLE": table.TableName(),
		},
		Runtime:      awslambda.Runtime_PROVIDED_AL2023(),
		Architecture: awslambda.Architecture_ARM_64(),
		LogGroup: awslogs.NewLogGroup(stack, jsii.String("ApiLambdaLogs"), &awslogs.LogGroupProps{
			Retention: awslogs.RetentionDays_ONE_WEEK,
		}),
	})
	table.GrantReadWriteData(fn)

	httpApi := awsapigatewayv2.NewHttpApi(stack, jsii.String("HttpApiGateway"), &awsapigatewayv2.HttpApiProps{
		DefaultIntegration: awsapigatewayv2integrations.NewHttpLambdaIntegration(jsii.String("LambdaIntegration"), fn, nil),
	})

	// The API is unauthenticated and writes to DynamoDB: cap request rates on the default stage.
	// Set on the existing CfnStage, since replacing the $default stage would fail to deploy.
	stage := httpApi.DefaultStage().Node().DefaultChild().(awsapigatewayv2.CfnStage)
	stage.SetDefaultRouteSettings(&awsapigatewayv2.CfnStage_RouteSettingsProperty{
		ThrottlingRateLimit:  jsii.Number(10),
		ThrottlingBurstLimit: jsii.Number(20),
	})

	awscdk.NewCfnOutput(stack, jsii.String("ApiUrl"), &awscdk.CfnOutputProps{Value: httpApi.Url()})

	return stack
}

func main() {
	app := awscdk.NewApp(nil)

	NewCdkStack(app, "FarmfaStack", &CdkStackProps{
		awscdk.StackProps{},
	})

	app.Synth(nil)
}
