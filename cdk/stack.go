package main

import (
	"fmt"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsssm"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

func NewPhoneNumbersStack(scope constructs.Construct, id string, cfg EnvConfig, props *awscdk.StackProps) awscdk.Stack {
	stack := awscdk.NewStack(scope, jsii.String(id), props)

	projectStackName := "phone-numbers-" + cfg.Env

	role := createBaseRole(stack, projectStackName)

	apigatewayResources := createAPIGatewayResources(stack, projectStackName, cfg, role)

	// The API is served only at its default execute-api endpoint. The front end
	// (qsweber/phone-numbers-web) proxies /api/* to it through its CloudFront distribution and reads
	// the endpoint's hostname from this parameter at deploy time, so it follows the API if the API
	// is ever replaced.
	apiHostname := fmt.Sprintf("%s.execute-api.%s.amazonaws.com", *apigatewayResources.Api.Ref(), cfg.Region)
	awsssm.NewCfnParameter(stack, jsii.String("ApiHostnameParameter"), &awsssm.CfnParameterProps{
		Name:        jsii.String(apiHostnameParameterName(cfg)),
		Type:        jsii.String("String"),
		Value:       jsii.String(apiHostname),
		Description: jsii.String("Hostname of the " + projectStackName + " API's execute-api endpoint"),
	})

	awscdk.NewCfnOutput(stack, jsii.String("LambdaName"), &awscdk.CfnOutputProps{
		Value: apigatewayResources.Function.FunctionName(),
	})
	awscdk.NewCfnOutput(stack, jsii.String("ApiURL"), &awscdk.CfnOutputProps{
		Value: jsii.String(fmt.Sprintf("https://%s/v1", apiHostname)),
	})

	return stack
}

// apiHostnameParameterName is the SSM parameter that holds the API's execute-api hostname, e.g.
// /phone-numbers/prod/api-hostname. phone-numbers-web reads it by this name.
func apiHostnameParameterName(cfg EnvConfig) string {
	return "/phone-numbers/" + cfg.Env + "/api-hostname"
}
