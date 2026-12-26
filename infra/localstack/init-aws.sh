#!/bin/bash
set -euo pipefail

awslocal dynamodb create-table \
  --table-name events \
  --attribute-definitions \
      AttributeName=developer_id,AttributeType=S \
      AttributeName=sk,AttributeType=S \
  --key-schema \
      AttributeName=developer_id,KeyType=HASH \
      AttributeName=sk,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST

echo "tabela events criada"