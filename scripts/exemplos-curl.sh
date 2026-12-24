#!/usr/bin/env bash
# Exemplos de uso da API, cada bloco mostra o status esperado
# Uso (Git Bash/Linux/macOS), com a API rodando e a memória vazia:
#   bash scripts/exemplos-curl.sh
# Outra URL:  API=http://localhost:9090 bash scripts/exemplos-curl.sh

API="${API:-http://localhost:8080}"

# imprime o título de cada exemplo
passo() {
  echo
  echo "=================================================="
  echo "== $1"
  echo "=================================================="
}

passo "1. health (200)"
curl -s -i "$API/health"

passo "2. POST válido (201)"
curl -s -i -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'

passo "3. POST válido, mais recente, outra ferramenta (201)"
curl -s -i -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"3b241101-e2bb-4255-8caf-4136c566a962","developer_id":"dev-123","tool":"copilot","quantity":15,"cost_usd":0.60,"timestamp":"2026-12-20T09:12:00Z"}'

passo "4. POST duplicado, mesmo event_id do passo 2 (409)"
curl -s -i -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'

passo "5. POST inválido: todos os erros de uma vez (400)"
curl -s -i -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"abc","developer_id":"","tool":"chatgpt","quantity":0,"cost_usd":-1,"timestamp":"2030-01-01T00:00:00Z"}'

passo "6. POST sem cost_usd (400: é obrigatório)"
curl -s -i -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"6f9619ff-8b86-4d01-b42d-00c04fc964ff","developer_id":"dev-123","tool":"bedrock","quantity":1000,"timestamp":"2026-12-10T08:00:00Z"}'

passo "7. POST com JSON malformado (400)"
curl -s -i -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"tool":'

passo "8. listar eventos: mais recente primeiro (200)"
curl -s -i "$API/developers/dev-123/events"

passo "9. listar com limit=1: só o mais recente (200)"
curl -s -i "$API/developers/dev-123/events?limit=1"

passo "10. limit inválido (400)"
curl -s -i "$API/developers/dev-123/events?limit=abc"

passo "11. limit acima de 100 (400)"
curl -s -i "$API/developers/dev-123/events?limit=101"

passo "12. developer sem eventos: lista vazia (200)"
curl -s -i "$API/developers/ninguem/events"

passo "13. resumo do mês (200)"
curl -s -i "$API/developers/dev-123/summary?month=2026-12"

passo "14. resumo sem month: usa o mês corrente (200 ou 404, conforme a data de hoje)"
curl -s -i "$API/developers/dev-123/summary"

passo "15. month inválido (400)"
curl -s -i "$API/developers/dev-123/summary?month=abc"

passo "16. mês sem dados (404)"
curl -s -i "$API/developers/dev-123/summary?month=2026-01"

echo
