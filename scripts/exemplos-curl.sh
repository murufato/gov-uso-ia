#!/usr/bin/env bash
# Exemplos de uso da API, cada bloco confere o status esperado e no final mostra um resumo
# Uso (Git Bash/Linux/macOS), com a API rodando e o banco vazio:
#   bash scripts/exemplos-curl.sh
# Outra URL:  API=http://localhost:9090 bash scripts/exemplos-curl.sh

API="${API:-http://localhost:8080}"

PASSOU=0
FALHOU=()
NAO_RODOU=()

# imprime o título de cada exemplo
passo() {
  echo
  echo "=================================================="
  echo "== $1"
  echo "=================================================="
}

# roda o curl, mostra a resposta e confere o status
# uso: exemplo "título" "status esperado (ex: 200 ou 200|404)" argumentos do curl
exemplo() {
  local titulo="$1" esperado="$2"
  shift 2
  passo "$titulo"

  local resposta
  if ! resposta=$(curl -s -i "$@"); then
    echo ">> não rodou: curl falhou, a API está no ar em $API?"
    NAO_RODOU+=("$titulo")
    return
  fi
  echo "$resposta"

  local status
  status=$(echo "$resposta" | head -n 1 | awk '{print $2}')
  if [[ "|$esperado|" == *"|$status|"* ]]; then
    echo ">> ok ($status)"
    PASSOU=$((PASSOU + 1))
  else
    echo ">> falhou: esperado $esperado, recebido $status"
    FALHOU+=("$titulo: esperado $esperado, recebido $status")
  fi
}

exemplo "1. health (200)" 200 \
  "$API/health"

exemplo "2. POST válido (201)" 201 \
  -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'

exemplo "3. POST válido, mais recente, outra ferramenta (201)" 201 \
  -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"3b241101-e2bb-4255-8caf-4136c566a962","developer_id":"dev-123","tool":"copilot","quantity":15,"cost_usd":0.60,"timestamp":"2026-12-20T09:12:00Z"}'

exemplo "4. POST duplicado, mesmo event_id do passo 2 (409)" 409 \
  -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'

exemplo "5. POST inválido: todos os erros de uma vez (400)" 400 \
  -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"abc","developer_id":"","tool":"chatgpt","quantity":0,"cost_usd":-1,"timestamp":"2030-01-01T00:00:00Z"}'

exemplo "6. POST sem cost_usd (400: é obrigatório)" 400 \
  -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"event_id":"6f9619ff-8b86-4d01-b42d-00c04fc964ff","developer_id":"dev-123","tool":"bedrock","quantity":1000,"timestamp":"2026-12-10T08:00:00Z"}'

exemplo "7. POST com JSON malformado (400)" 400 \
  -X POST "$API/events" \
  -H "Content-Type: application/json" \
  -d '{"tool":'

exemplo "8. listar eventos: mais recente primeiro (200)" 200 \
  "$API/developers/dev-123/events"

exemplo "9. listar com limit=1: só o mais recente (200)" 200 \
  "$API/developers/dev-123/events?limit=1"

exemplo "10. limit inválido (400)" 400 \
  "$API/developers/dev-123/events?limit=abc"

exemplo "11. limit acima de 100 (400)" 400 \
  "$API/developers/dev-123/events?limit=101"

exemplo "12. developer sem eventos: lista vazia (200)" 200 \
  "$API/developers/ninguem/events"

exemplo "13. resumo do mês (200)" 200 \
  "$API/developers/dev-123/summary?month=2026-12"

exemplo "14. resumo sem month: usa o mês corrente (200 ou 404, conforme a data de hoje)" "200|404" \
  "$API/developers/dev-123/summary"

exemplo "15. month inválido (400)" 400 \
  "$API/developers/dev-123/summary?month=abc"

exemplo "16. mês sem dados (404)" 404 \
  "$API/developers/dev-123/summary?month=2026-01"

# resumo final
TOTAL=$((PASSOU + ${#FALHOU[@]} + ${#NAO_RODOU[@]}))
echo
echo "=================================================="
echo "== RESUMO"
echo "=================================================="
echo "passaram:    $PASSOU de $TOTAL"
echo "falharam:    ${#FALHOU[@]}"
for f in "${FALHOU[@]}"; do
  echo "  - $f"
done
echo "não rodaram: ${#NAO_RODOU[@]}"
for n in "${NAO_RODOU[@]}"; do
  echo "  - $n"
done
echo

if [ ${#FALHOU[@]} -gt 0 ] || [ ${#NAO_RODOU[@]} -gt 0 ]; then
  exit 1
fi
