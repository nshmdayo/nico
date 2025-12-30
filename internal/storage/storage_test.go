package storage

import (
	"testing"

	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbiface"
)

type mockDynamoDB struct {
	dynamodbiface.DynamoDBAPI
	PutItemOutput *dynamodb.PutItemOutput
	PutItemErr    error
	PutItemInput  *dynamodb.PutItemInput
}

func (m *mockDynamoDB) PutItem(input *dynamodb.PutItemInput) (*dynamodb.PutItemOutput, error) {
	m.PutItemInput = input
	return m.PutItemOutput, m.PutItemErr
}

func TestPutFeed(t *testing.T) {
	mockSvc := &mockDynamoDB{
		PutItemOutput: &dynamodb.PutItemOutput{},
	}
	client := &Client{db: mockSvc}

	feed := Feed{URL: "http://example.com/rss"}
	err := client.PutFeed(feed)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if *mockSvc.PutItemInput.TableName != "rss-feeds" {
		t.Errorf("expected table name rss-feeds, got %s", *mockSvc.PutItemInput.TableName)
	}

	if mockSvc.PutItemInput.Item["url"].S == nil || *mockSvc.PutItemInput.Item["url"].S != "http://example.com/rss" {
		t.Errorf("expected url to be http://example.com/rss, got %v", mockSvc.PutItemInput.Item["url"])
	}
}
