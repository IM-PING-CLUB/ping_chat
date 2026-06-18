package xdynamodb

import (
	"ping_chat/pkg/common/xlog"
	"ping_chat/pkg/conf"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
)

var (
	cli *DynamoDBClient
)

type DynamoDBClient struct {
	cfg *conf.DynamoDB
	db  *dynamodb.DynamoDB
}

func NewDynamoDBClient(cfg *conf.DynamoDB) *DynamoDBClient {
	var (
		sess *session.Session
		err  error
	)
	cli = &DynamoDBClient{cfg: cfg}
	if cfg == nil {
		return cli
	}
	awsCfg := &aws.Config{
		Credentials: credentials.NewStaticCredentials(cfg.AccessKey, cfg.SecretKey, ""),
		Region:      aws.String(cfg.Region),
		DisableSSL:  aws.Bool(cfg.DisableSSL),
		MaxRetries:  aws.Int(cfg.MaxRetries),
	}
	if cfg.Endpoint != "" {
		awsCfg.Endpoint = aws.String(cfg.Endpoint)
	}
	sess, err = session.NewSession(awsCfg)
	if err != nil {
		xlog.Error(err.Error())
		return cli
	}
	cli.db = dynamodb.New(sess)
	return cli
}

func GetClient() *dynamodb.DynamoDB {
	if cli == nil {
		return nil
	}
	return cli.db
}

func TableName(name string) string {
	if cli == nil || cli.cfg == nil {
		return name
	}
	return cli.cfg.TablePrefix + name
}

func PutItem(input *dynamodb.PutItemInput) (*dynamodb.PutItemOutput, error) {
	return GetClient().PutItem(input)
}

func GetItem(input *dynamodb.GetItemInput) (*dynamodb.GetItemOutput, error) {
	return GetClient().GetItem(input)
}

func UpdateItem(input *dynamodb.UpdateItemInput) (*dynamodb.UpdateItemOutput, error) {
	return GetClient().UpdateItem(input)
}

func DeleteItem(input *dynamodb.DeleteItemInput) (*dynamodb.DeleteItemOutput, error) {
	return GetClient().DeleteItem(input)
}

func Query(input *dynamodb.QueryInput) (*dynamodb.QueryOutput, error) {
	return GetClient().Query(input)
}

func Scan(input *dynamodb.ScanInput) (*dynamodb.ScanOutput, error) {
	return GetClient().Scan(input)
}
