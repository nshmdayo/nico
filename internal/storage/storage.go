package storage

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbiface"
)

type Feed struct {
	URL string `json:"url"`
}

type Client struct {
	db dynamodbiface.DynamoDBAPI
}

func NewClient() *Client {
	sess := session.Must(session.NewSession())
	svc := dynamodb.New(sess)
	return &Client{
		db: svc,
	}
}

func (c *Client) PutFeed(feed Feed) error {
	av, err := dynamodbattribute.MarshalMap(feed)
	if err != nil {
		return err
	}

	input := &dynamodb.PutItemInput{
		Item:      av,
		TableName: aws.String("rss-feeds"),
	}

	_, err = c.db.PutItem(input)
	return err
}
