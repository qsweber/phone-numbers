package main

import (
	"fmt"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func NewPhoneNumbersStack(scope constructs.Construct, id string, cfg EnvConfig, props *awscdk.StackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, jsii.String(id), props)

	projectStackName := "phone-numbers-" + cfg.Env

	role := createBaseRole(stack, projectStackName)

	apigatewayResources := createAPIGatewayResources(stack, projectStackName, cfg, role)

	// The API is served only at its default execute-api endpoint (no custom domain). The front end
	// (qsweber/phone-numbers-web) proxies /api/* to it through its CloudFront distribution; its
	// config holds this endpoint's hostname, so update it there if the API is ever replaced.
	apiHostname := fmt.Sprintf("%s.execute-api.%s.amazonaws.com", *apigatewayResources.Api.Ref(), cfg.Region)

	awscdk.NewCfnOutput(stack, jsii.String("LambdaName"), &awscdk.CfnOutputProps{
		Value: apigatewayResources.Function.FunctionName(),
	})
	awscdk.NewCfnOutput(stack, jsii.String("ApiURL"), &awscdk.CfnOutputProps{
		Value: jsii.String(fmt.Sprintf("https://%s/v1", apiHostname)),
	})

	return stack
}
