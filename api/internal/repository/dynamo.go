package repository

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/murufato/gov-uso-ia/api/internal/model"
)

// partition key dos itens que formam a lista de developers
const developersKey = "DEVELOPERS"

// Dynamo guarda os eventos numa tabela do DynamoDB
type Dynamo struct {
	client *dynamodb.Client
	table  string
}

// garante na compilação que Dynamo implementa Repository
var _ Repository = (*Dynamo)(nil)

// item é o formato do evento como fica gravado na tabela
type item struct {
	DeveloperID string    `dynamodbav:"developer_id"`
	SK          string    `dynamodbav:"sk"`
	EventID     string    `dynamodbav:"event_id"`
	Tool        string    `dynamodbav:"tool"`
	Quantity    float64   `dynamodbav:"quantity"`
	CostUSD     *float64  `dynamodbav:"cost_usd"`
	Timestamp   time.Time `dynamodbav:"timestamp"`
}

// NewDynamo cria o cliente do Dynamo, com endpoint opcional para o LocalStack
func NewDynamo(ctx context.Context, endpoint, region, table string) (*Dynamo, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, err
	}

	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})

	return &Dynamo{client: client, table: table}, nil
}

// converte evento em item utilizado pelo arquivo
func toItem(e model.Event) item {
	ts := e.Timestamp.UTC()
	return item{
		DeveloperID: e.DeveloperID,
		SK:          ts.Format(time.RFC3339) + "#" + e.EventID,
		EventID:     e.EventID,
		Tool:        e.Tool,
		Quantity:    e.Quantity,
		CostUSD:     e.CostUSD,
		Timestamp:   ts,
	}
}

// contrario da funcao acima, converte item em Event
func toEvents(items []item) []model.Event {
	events := make([]model.Event, 0, len(items))
	for _, it := range items {
		events = append(events, model.Event{
			EventID:     it.EventID,
			DeveloperID: it.DeveloperID,
			Tool:        it.Tool,
			Quantity:    it.Quantity,
			CostUSD:     it.CostUSD,
			Timestamp:   it.Timestamp,
		})
	}
	return events
}

// salva o developer na lista e o evento
func (d *Dynamo) Save(ctx context.Context, e model.Event) error {
	av, err := attributevalue.MarshalMap(toItem(e))
	if err != nil {
		return err
	}

	// se o developer já está na lista, só sobrescreve
	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.table),
		Item: map[string]types.AttributeValue{
			"developer_id": &types.AttributeValueMemberS{Value: developersKey},
			"sk":           &types.AttributeValueMemberS{Value: e.DeveloperID},
		},
	})
	if err != nil {
		return err
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(d.table),
		Item:                av,
		ConditionExpression: aws.String("attribute_not_exists(sk)"),
	})

	var cond *types.ConditionalCheckFailedException
	if errors.As(err, &cond) {
		return ErrDuplicate
	}
	return err
}

// funcao que lista os eventos por dev
func (d *Dynamo) ListByDeveloper(ctx context.Context, developerID string, limit int) ([]model.Event, error) {
	out, err := d.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		KeyConditionExpression: aws.String("developer_id = :d"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":d": &types.AttributeValueMemberS{Value: developerID},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, err
	}

	var items []item
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &items); err != nil {
		return nil, err
	}
	return toEvents(items), nil
}

// funcao que recupera os eventos no mes
func (d *Dynamo) ListByMonth(ctx context.Context, developerID, month string) ([]model.Event, error) {
	p := dynamodb.NewQueryPaginator(d.client, &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		KeyConditionExpression: aws.String("developer_id = :d AND begins_with(sk, :m)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":d": &types.AttributeValueMemberS{Value: developerID},
			":m": &types.AttributeValueMemberS{Value: month},
		},
	})

	var items []item
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		var pageItems []item
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &pageItems); err != nil {
			return nil, err
		}
		items = append(items, pageItems...)
	}
	return toEvents(items), nil
}

// funcao que lista os developers, em ordem alfabetica
func (d *Dynamo) ListDevelopers(ctx context.Context) ([]string, error) {
	p := dynamodb.NewQueryPaginator(d.client, &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		KeyConditionExpression: aws.String("developer_id = :d"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":d": &types.AttributeValueMemberS{Value: developersKey},
		},
	})

	devs := []string{}
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		var items []item
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &items); err != nil {
			return nil, err
		}
		for _, it := range items {
			devs = append(devs, it.SK)
		}
	}
	return devs, nil
}

// funcao que verifica se o banco ok
func (d *Dynamo) Ping(ctx context.Context) error {
	_, err := d.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(d.table),
	})
	return err
}
