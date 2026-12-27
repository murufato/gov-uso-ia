#!/usr/bin/env bash
# Popula a API com dados para a demonstração
# Uso (Git Bash/Linux/macOS), com o docker compose de pé:
#   bash scripts/seed.sh              18 válidos e 3 inválidos (padrão)
#   bash scripts/seed.sh 50 5         50 válidos e 5 inválidos
#   API=http://localhost:9090 bash scripts/seed.sh
#
# Os 18 primeiros válidos são fixos (3 developers, 3 ferramentas, out a dez de 2026):
# rodar de novo não duplica, a API responde 409 e o script conta como "já existia"
# Acima de 18, os extras são gerados com event_id aleatório, então somam a cada execução.
# Quanto mais extras, mais developers (1 a cada 10 eventos) e mais meses (1 a cada 30, até 12),
# com os eventos repartidos por igual entre developers e meses

API="${API:-http://localhost:8080}"
VALIDOS="${1:-18}"
INVALIDOS="${2:-3}"

for n in "$VALIDOS" "$INVALIDOS"; do
  if ! [[ "$n" =~ ^[0-9]+$ ]]; then
    echo "As quantidades precisam ser números inteiros. Ex.: bash scripts/seed.sh 50 5"
    exit 1
  fi
done
TOTAL=$((VALIDOS + INVALIDOS))

CRIADOS=0
JA_EXISTIAM=0
REJEITADOS=0
FALHAS=()
ITEM=0

# número do item na frente de cada linha, alinhado pelo total de itens
LARGURA=${#TOTAL}
numero() {
  ITEM=$((ITEM + 1))
  printf "%${LARGURA}d) " "$ITEM"
}

RESP=$(mktemp)
trap 'rm -f "$RESP"' EXIT

# manda um POST /events e devolve só o status HTTP
post() {
  curl -s -o "$RESP" -w "%{http_code}" -X POST "$API/events" \
    -H "Content-Type: application/json" -d "$1"
}

# evento válido: espera 201, aceita 409 quando o evento já existe
# uso: valido event_id developer_id tool quantity cost_usd timestamp
valido() {
  local json status linha
  json=$(printf '{"event_id":"%s","developer_id":"%s","tool":"%s","quantity":%s,"cost_usd":%s,"timestamp":"%s"}' \
    "$1" "$2" "$3" "$4" "$5" "$6")
  status=$(post "$json")
  linha=$(printf '%s  %-7s  %s' "$2" "$3" "$6")
  numero

  case "$status" in
    201) CRIADOS=$((CRIADOS + 1)); echo "201  $linha" ;;
    409) JA_EXISTIAM=$((JA_EXISTIAM + 1)); echo "409  $linha  (já existia)" ;;
    *)   FALHAS+=("$2 $3 $6: esperado 201, recebido $status"); echo "$status  $linha  (falhou)" ;;
  esac
}

# evento inválido: espera 400 e mostra os erros devolvidos pela API
# uso: invalido "descrição" 'json'
invalido() {
  local status
  status=$(post "$2")
  numero
  if [ "$status" = "400" ]; then
    REJEITADOS=$((REJEITADOS + 1))
    echo "400  $1"
    printf "%${LARGURA}s  %s\n" "" "   $(cat "$RESP")"
  else
    FALHAS+=("$1: esperado 400, recebido $status")
    echo "$status  $1  (falhou)"
  fi
}

# UUID v4 a partir do $RANDOM, sem depender de uuidgen
# grava em UUID em vez de imprimir: com $(uuid) o sorteio rodaria num subshell
# e o $RANDOM do script não avançaria, repetindo ids
uuid() {
  printf -v UUID '%04x%04x-%04x-4%03x-%04x-%04x%04x%04x' \
    $RANDOM $RANDOM $RANDOM $((RANDOM & 0x0fff)) $(((RANDOM & 0x3fff) | 0x8000)) \
    $RANDOM $RANDOM $RANDOM
}

# evento válido gerado: o número do extra decide developer e mês em rodízio,
# cada mês e cada developer recebem a mesma quantidade; ferramenta, dia e valores são sorteados
# uso: extra numero_do_extra
extra() {
  local n=$1 tools=(devin copilot bedrock)
  local dev=${DEVS[n % N_DEVS]} tool=${tools[RANDOM % 3]}
  local mes=$((12 - n % N_MESES))
  # dezembro vai só até o dia 26 para nunca cair no futuro
  local max_dia=28
  if [ "$mes" -eq 12 ]; then
    max_dia=26
  fi
  local dia=$((1 + RANDOM % max_dia)) hora=$((8 + RANDOM % 12)) min=$((RANDOM % 60))
  local ts qty cost
  ts=$(printf '2026-%02d-%02dT%02d:%02d:00Z' "$mes" "$dia" "$hora" "$min")

  # quantidade e custo na escala de cada ferramenta (ACUs, requisições, tokens)
  case "$tool" in
    devin)   qty=$((1 + RANDOM % 15)); cost=$(printf '%d.%02d' $((qty * 2)) $((RANDOM % 100))) ;;
    copilot) qty=$((20 + RANDOM % 200)); cost=$(printf '%d.%02d' $((qty / 25)) $((RANDOM % 100))) ;;
    bedrock) qty=$(((1 + RANDOM % 100) * 10000)); cost=$(printf '%d.%02d' $((qty / 300000)) $((RANDOM % 100))) ;;
  esac

  uuid
  valido "$UUID" "$dev" "$tool" "$qty" "$cost" "$ts"
}

# os 18 eventos fixos da demonstração
FIXOS=(
  "5746448b-7eb9-44ae-81a5-625b93fcd03f dev-123 devin   8.5     19.13 2026-10-06T13:20:00Z"
  "a12ff719-2dbf-4005-91ab-be64f3c03c1d dev-123 copilot 140     5.60  2026-11-04T12:05:00Z"
  "b30b1a86-0288-40cf-bb49-0c5b75c538cb dev-123 bedrock 320000  0.96  2026-11-18T17:45:00Z"
  "40a7144d-e0b6-4f69-80b8-8a60ec206b28 dev-123 devin   12.5    28.13 2026-12-15T10:30:00Z"
  "868b826d-d3c0-44c6-b890-89f626a365bc dev-123 copilot 95      3.80  2026-12-18T14:10:00Z"
  "ca4646d1-5092-4166-99bd-e669fced870f dev-123 bedrock 510000  1.53  2026-12-22T19:00:00Z"
  "015dddb4-dc46-4d5d-8f85-0a19c63d4fa6 dev-456 copilot 210     8.40  2026-10-09T11:00:00Z"
  "a4946f2c-ebff-44c7-ab76-e2526b94ee28 dev-456 bedrock 150000  0.45  2026-10-27T16:30:00Z"
  "3cd0d049-536a-4525-aa1e-fa989e6a4c56 dev-456 devin   4       9.00  2026-11-12T13:15:00Z"
  "48e04d18-6170-4a74-9793-18e6d642be37 dev-456 copilot 180     7.20  2026-12-02T12:40:00Z"
  "e36de61b-dd19-4a67-ad1e-86400c0cdcda dev-456 devin   6.5     14.63 2026-12-10T18:20:00Z"
  "45ca732f-8cdf-4a81-be99-f58f76860ce9 dev-456 copilot 60      2.40  2026-12-23T15:05:00Z"
  "2d6184e1-d018-4bb3-b601-cc9a25abe7d5 dev-789 bedrock 900000  2.70  2026-10-14T20:10:00Z"
  "be093953-235a-4489-9eeb-015f71487172 dev-789 bedrock 450000  1.35  2026-11-07T10:50:00Z"
  "46d745be-41bd-4f19-8d75-bb31c7ffc6a1 dev-789 devin   10      22.50 2026-11-25T14:00:00Z"
  "f69183bd-d86a-43e4-9376-97132596a7e6 dev-789 bedrock 1200000 3.60  2026-12-05T21:30:00Z"
  "833406dc-6545-40dc-ab11-fd8aae66bc61 dev-789 copilot 75      3.00  2026-12-16T11:25:00Z"
  "51b17ccc-b3d9-4bde-b7fd-0e58fcb942b4 dev-789 devin   3       6.75  2026-12-24T09:40:00Z"
)

# os 3 tipos de inválido, repetidos em ciclo se pedirem mais
INVALIDOS_DESC=(
  "todos os campos errados"
  "ferramenta fora da lista"
  "sem cost_usd e com data no futuro"
)
INVALIDOS_JSON=(
  '{"event_id":"abc","developer_id":"","tool":"chatgpt","quantity":0,"cost_usd":-1,"timestamp":"2030-01-01T00:00:00Z"}'
  '{"event_id":"ce4b6eb2-ca5c-43ba-9eb1-80904ac5b999","developer_id":"dev-123","tool":"chatgpt","quantity":10,"cost_usd":1.5,"timestamp":"2026-12-20T10:00:00Z"}'
  '{"event_id":"6b7243b3-9128-46a7-b810-01cdaf0a28db","developer_id":"dev-456","tool":"devin","quantity":2,"timestamp":"2030-06-01T00:00:00Z"}'
)

# quantos developers e meses os extras usam, crescendo com o volume
EXTRAS=$((VALIDOS > ${#FIXOS[@]} ? VALIDOS - ${#FIXOS[@]} : 0))
N_DEVS=$(((EXTRAS + 9) / 10))
N_MESES=$(((EXTRAS + 29) / 30))
if [ "$N_DEVS" -lt 3 ]; then N_DEVS=3; fi
if [ "$N_DEVS" -gt 900 ]; then N_DEVS=900; fi
if [ "$N_MESES" -lt 3 ]; then N_MESES=3; fi
if [ "$N_MESES" -gt 12 ]; then N_MESES=12; fi

# com developers e meses sem divisor comum, o rodízio passa cada developer por todos os meses
mdc() {
  local a=$1 b=$2
  while [ "$b" -ne 0 ]; do
    set -- "$b" $((a % b))
    a=$1 b=$2
  done
  echo "$a"
}
while [ "$(mdc "$N_DEVS" "$N_MESES")" -ne 1 ]; do
  N_DEVS=$((N_DEVS + 1))
done

# começa pelos 3 da demo e completa com ids de 3 algarismos que não se repetem
# (137 e 900 não têm divisor em comum, então i * 137 % 900 passa por todos os valores)
DEVS=(dev-123 dev-456 dev-789)
for ((i = 1; ${#DEVS[@]} < N_DEVS; i++)); do
  id=$(printf 'dev-%03d' $(((i * 137) % 900 + 100)))
  if [[ " ${DEVS[*]} " != *" $id "* ]]; then
    DEVS+=("$id")
  fi
done

if ! curl -s -o /dev/null "$API/health"; then
  echo "API fora do ar em $API. Suba antes com: docker compose up -d"
  exit 1
fi

echo "== $VALIDOS eventos válidos"
if [ "$EXTRAS" -gt 0 ]; then
  printf '   %d fixos + %d gerados entre %d developers, de %02d/2026 a 12/2026\n' \
    "$((VALIDOS - EXTRAS))" "$EXTRAS" "$N_DEVS" "$((13 - N_MESES))"
fi
for ((i = 0; i < VALIDOS; i++)); do
  if [ "$i" -lt "${#FIXOS[@]}" ]; then
    # shellcheck disable=SC2086 # a linha é separada em campos de propósito
    valido ${FIXOS[$i]}
  else
    extra $((i - ${#FIXOS[@]}))
  fi
done

echo
echo "== $INVALIDOS eventos inválidos (devem voltar 400)"
for ((i = 0; i < INVALIDOS; i++)); do
  invalido "${INVALIDOS_DESC[i % 3]}" "${INVALIDOS_JSON[i % 3]}"
done

echo
echo "=================================================="
echo "== RESUMO"
echo "=================================================="
echo "criados:         $CRIADOS"
echo "já existiam:     $JA_EXISTIAM"
echo "inválidos (400): $REJEITADOS de $INVALIDOS"
echo "falhas:          ${#FALHAS[@]}"
for f in "${FALHAS[@]}"; do
  echo "  - $f"
done
echo

if [ ${#FALHAS[@]} -gt 0 ]; then
  exit 1
fi
