package database

import (
	"fmt"
	"lambda-func/types"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

const (
	TableName = "Users"
)

type UserStore interface {
	DoesUserExist(username string) (bool, error)
	CreateUser(user types.User) error
	GetUser(username string) (types.User, error)
}


type DynomoDBClient struct {
	databaseStore *dynamodb.DynamoDB
}

func NewDynamoDBClient() DynomoDBClient {
	dbSession := session.Must(session.NewSession())
	db := dynamodb.New(dbSession)



	return DynomoDBClient{
		databaseStore: db,
	}
}

func (u DynomoDBClient) DoesUserExist(username string) (bool, error) {
	result, err := u.databaseStore.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]*dynamodb.AttributeValue{
			"Username": {
				S: aws.String(username),
			},
		},
	})

	if err != nil {
		return true, err
	}

	if result.Item == nil {
		return false, nil
	}

	return true, nil

}

func (u DynomoDBClient) CreateUser(user types.User) error {
	item := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]*dynamodb.AttributeValue{
			"Username": {
				S: aws.String(user.Username),
			},
			"Password": {
				S: aws.String(user.PasswordHash),
			},
		},

	}

	_, err := u.databaseStore.PutItem(item)
	if err != nil {
		return err 
	}

	return nil

}

func (u DynomoDBClient) GetUser(username string) (types.User, error) {
	var user types.User
	result, err := u.databaseStore.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]*dynamodb.AttributeValue{
			"Username": {
				S: aws.String(username),
			},
		},
	})

	if err != nil {
		return user, err
	}
	if result.Item == nil {
		return user, fmt.Errorf("user not found")
	}

	err = dynamodbattribute.UnmarshalMap(result.Item, &user)
	if err != nil {
		return user, err
	}
	return user, nil

}