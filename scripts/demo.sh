#!/usr/bin/env bash
# Sobe o ambiente do zero e deixa pronto para a demonstração:
#   1. derruba o que estiver rodando (o banco do LocalStack começa vazio)
#   2. builda e sobe LocalStack, API e frontend
#   3. espera a API e o frontend responderem
#   4. roda o seed
#   5. abre o navegador na tela
# Uso (Git Bash/Linux/macOS), na raiz do repositório:
#   bash scripts/demo.sh                 18 válidos e 3 inválidos (padrão)
#   bash scripts/demo.sh 50 5            50 válidos e 5 inválidos
#   bash scripts/demo.sh 50 5 --manter   não apaga os dados que já estão no banco

set -euo pipefail

# roda a partir da raiz do repositório, de onde quer que o script seja chamado
cd "$(dirname "$0")/.."

API="http://localhost:8080"
FRONT="http://localhost:4200"

# números vão para o seed na ordem (válidos, inválidos); --manter pode vir em qualquer posição
MANTER=false
QUANTIDADES=()
for arg in "$@"; do
  case "$arg" in
    --manter) MANTER=true ;;
    *) QUANTIDADES+=("$arg") ;;
  esac
done

passo() {
  echo
  echo "== $1"
}

# tenta a URL a cada 2s até responder ou estourar o tempo
esperar() {
  local nome="$1" url="$2" limite="$3" passado=0
  until curl -s -o /dev/null "$url"; do
    if [ "$passado" -ge "$limite" ]; then
      echo "$nome não respondeu em ${limite}s. Veja os logs com: docker compose logs"
      exit 1
    fi
    sleep 2
    passado=$((passado + 2))
  done
  echo "$nome ok ($url)"
}

if ! docker info >/dev/null 2>&1; then
  echo "Docker não está rodando. Abra o Docker Desktop e tente de novo."
  exit 1
fi

if [ "$MANTER" = false ]; then
  passo "derrubando o ambiente anterior"
  docker compose down
fi

passo "subindo LocalStack, API e frontend"
docker compose up -d --build

passo "esperando os serviços"
esperar "API" "$API/health" 120
# o primeiro start do ng serve compila o app, por isso o tempo maior
esperar "Frontend" "$FRONT" 180

passo "populando o banco"
bash scripts/seed.sh ${QUANTIDADES[@]+"${QUANTIDADES[@]}"}

passo "pronto"
echo "Tela:  $FRONT"
echo "API:   $API"
echo "Para desligar: docker compose down"

# abre o navegador conforme o sistema, sem falhar se não conseguir
case "$(uname -s)" in
  MINGW* | MSYS* | CYGWIN*) start "$FRONT" ;;
  Darwin) open "$FRONT" ;;
  *) xdg-open "$FRONT" >/dev/null 2>&1 || true ;;
esac
