package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"

	"github.com/murufato/gov-uso-ia/api/internal/model"
)

// testes de integração: falam com o DynamoDB de verdade (LocalStack do compose)
// rodar com: DYNAMODB_ENDPOINT=http://localhost:4566 go test ./internal/repository -v

// newTestDynamo cria uma tabela só para o teste e apaga no fim, sem tocar na tabela da demo
// pula o teste se o LocalStack não estiver no ar
func newTestDynamo(t *testing.T) *Dynamo {
	t.Helper()

	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	if endpoint == "" {
		t.Skip("DYNAMODB_ENDPOINT não definido, pulando teste de integração")
	}

	// o SDK exige credenciais, mas o LocalStack aceita qualquer valor
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	table := "events-teste-" + uuid.NewString()
	d, err := NewDynamo(ctx, endpoint, "us-east-1", table)
	if err != nil {
		t.Fatalf("NewDynamo: %v", err)
	}

	// mesmas chaves do infra/localstack/init-aws.sh: se mudar lá, mudar aqui
	_, err = d.client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(table),
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("developer_id"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("sk"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("developer_id"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("sk"), KeyType: types.KeyTypeRange},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	if err != nil {
		t.Skipf("LocalStack não respondeu (%v), pulando teste de integração", err)
	}

	// roda no fim do teste, passando ou falhando
	t.Cleanup(func() {
		_, err := d.client.DeleteTable(context.Background(), &dynamodb.DeleteTableInput{TableName: aws.String(table)})
		if err != nil {
			t.Logf("não consegui apagar a tabela %s: %v", table, err)
		}
	})

	return d
}

func newEvent(developerID, timestamp string) model.Event {
	ts, _ := time.Parse(time.RFC3339, timestamp)
	cost := 1.0
	return model.Event{
		EventID:     uuid.NewString(),
		DeveloperID: developerID,
		Tool:        "devin",
		Quantity:    1,
		CostUSD:     &cost,
		Timestamp:   ts,
	}
}

func TestDynamo_ListByDeveloperOrdemDecrescente(t *testing.T) {
	d := newTestDynamo(t)
	ctx := context.Background()

	// grava fora de ordem de propósito
	for _, ts := range []string{"2026-12-10T10:00:00Z", "2026-12-20T10:00:00Z", "2026-12-01T10:00:00Z"} {
		if err := d.Save(ctx, newEvent("dev-teste", ts)); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}

	got, err := d.ListByDeveloper(ctx, "dev-teste", 10)
	if err != nil {
		t.Fatalf("ListByDeveloper: %v", err)
	}

	want := []string{"2026-12-20T10:00:00Z", "2026-12-10T10:00:00Z", "2026-12-01T10:00:00Z"}
	if len(got) != len(want) {
		t.Fatalf("esperava %d eventos, veio %d", len(want), len(got))
	}
	for i, e := range got {
		if e.Timestamp.Format(time.RFC3339) != want[i] {
			t.Errorf("posição %d: esperava %s, veio %s", i, want[i], e.Timestamp.Format(time.RFC3339))
		}
	}
}

func TestDynamo_SaveDuplicado(t *testing.T) {
	d := newTestDynamo(t)
	ctx := context.Background()
	e := newEvent("dev-teste", "2026-12-15T10:30:00Z")

	if err := d.Save(ctx, e); err != nil {
		t.Fatalf("primeiro Save: %v", err)
	}

	// mesmo evento de novo: a ConditionExpression do Save tem que recusar
	err := d.Save(ctx, e)
	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("esperava ErrDuplicate, veio %v", err)
	}

	// e o primeiro continua lá, sozinho
	got, err := d.ListByDeveloper(ctx, "dev-teste", 10)
	if err != nil {
		t.Fatalf("ListByDeveloper: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("esperava 1 evento, veio %d", len(got))
	}
}

func TestDynamo_ListByMonthSoOMesPedido(t *testing.T) {
	d := newTestDynamo(t)
	ctx := context.Background()

	// as duas pontas de dezembro entram, os vizinhos colados não
	timestamps := []string{
		"2026-11-30T23:59:59Z", // último segundo de novembro
		"2026-12-01T00:00:00Z", // primeiro segundo de dezembro
		"2026-12-15T10:00:00Z",
		"2026-12-31T23:59:59Z", // último segundo de dezembro
		"2027-01-01T00:00:00Z", // primeiro segundo de janeiro
	}
	for _, ts := range timestamps {
		if err := d.Save(ctx, newEvent("dev-teste", ts)); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}

	got, err := d.ListByMonth(ctx, "dev-teste", "2026-12")
	if err != nil {
		t.Fatalf("ListByMonth: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("esperava 3 eventos de dezembro, veio %d", len(got))
	}
	for _, e := range got {
		if e.Timestamp.Format("2006-01") != "2026-12" {
			t.Errorf("evento fora de dezembro: %s", e.Timestamp.Format(time.RFC3339))
		}
	}
}
