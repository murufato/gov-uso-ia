# AI Usage Tracker

[![CI](https://github.com/murufato/gov-uso-ia/actions/workflows/ci.yml/badge.svg)](https://github.com/murufato/gov-uso-ia/actions/workflows/ci.yml)

Controle de consumo de ferramentas de IA (Devin, GitHub Copilot e Amazon Bedrock) por pessoa desenvolvedora. A API em Go recebe os eventos, valida e grava no DynamoDB. A tela em Angular mostra o resumo do mês e os eventos recentes de um developer.

```text
Gravar:  curl / seed.sh ───POST────▶ API Go :8080 ──▶ DynamoDB (LocalStack :4566)
Ler:     Angular :4200 ──GET/proxy─▶ API Go :8080 ──▶ DynamoDB (LocalStack :4566)
```

## Como rodar

Só precisa de Docker com Compose. Os comandos deste README são para um terminal bash (no Windows, o Git Bash), a partir da raiz do repositório.

```bash
docker compose up --build
```

| Endereço             | O que é                                         |
| --------------------- | ------------------------------------------------ |
| http://localhost:4200 | tela                                             |
| http://localhost:8080 | API                                              |
| http://localhost:8081 | documentação da API no Swagger UI, só leitura |
| http://localhost:4566 | LocalStack                                       |

Com tudo no ar, popule o banco em outro terminal:

```bash
bash scripts/seed.sh
```

São 18 eventos válidos (`dev-123`, `dev-456` e `dev-789`, as 3 ferramentas, de outubro a dezembro de 2026) e 3 inválidos, para mostrar o 400. Rodar de novo não duplica: a API responde 409. Para mais volume, passe as quantidades de válidos e inválidos:

```bash
bash scripts/seed.sh 50 5
```

Os que passam de 18 são sorteados, então somam a cada execução.

**A tela abre no mês atual. Para ver os dados do seed, escolha dezembro de 2026 no seletor de mês.**

Se preferir um comando só, o `demo.sh` derruba o ambiente anterior, sobe tudo, espera os serviços, roda o seed e abre o navegador:

```bash
bash scripts/demo.sh
```

Ele aceita as mesmas quantidades (`bash scripts/demo.sh 50 5`) e a opção `--manter`, que não derruba o que já está rodando.

Para parar e limpar:

```bash
docker compose down -v
```

O LocalStack guarda os dados em memória. Se o container dele reiniciar, a tabela é recriada vazia e é só rodar o seed de novo.

### Variáveis de ambiente

O compose já define todas.

| Variável                                                        | Quem lê | Para quê                                                                                    |
| ---------------------------------------------------------------- | -------- | -------------------------------------------------------------------------------------------- |
| `PORT`                                                         | API      | porta HTTP, padrão `8080`                                                                 |
| `DYNAMODB_TABLE`                                               | API      | nome da tabela. Vazia, a API guarda tudo em memória, sem banco                              |
| `DYNAMODB_ENDPOINT`                                            | API      | endereço do LocalStack. Vazia, o SDK usa o endpoint da AWS                                  |
| `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | API      | exigidas pelo SDK. As credenciais são `test`/`test`, o LocalStack aceita qualquer valor |
| `API_URL`                                                      | front    | para onde o proxy manda as chamadas, padrão `http://localhost:8080`                       |

O `init-aws.sh` cria a tabela com o nome fixo `events`. Para trocar o nome no ambiente local, mude também nele e no healthcheck do compose.

## Como testar

Para rodar os testes fora do Docker precisa de Go 1.27 e Node 24 (24.15 ou mais novo).

**Go**, validação, resumo e handlers (com o repositório em memória):

```bash
cd api
go test ./...
```

**Integração com o DynamoDB**. Sem `DYNAMODB_ENDPOINT` esses testes são pulados. Cada um cria a própria tabela e apaga no fim, então não mexe nos dados da demo:

```bash
docker compose up -d --wait localstack
cd api
DYNAMODB_ENDPOINT=http://localhost:4566 go test ./internal/repository -v -count=1
```

**Angular**, service, componentes e pipe:

```bash
cd frontend
npm ci
npx ng test --watch=false
```

**API de ponta a ponta**, com 16 chamadas de curl que conferem o status de cada resposta. Precisa do banco vazio, porque usa `event_id` fixo e espera 201:

```bash
docker compose down -v
docker compose up -d --build --wait
bash scripts/exemplos-curl.sh
```

O [CI](.github/workflows/ci.yml) roda a cada push na `main` e em pull request, com 3 jobs:

- `api`: gofmt, vet, testes e build
- `frontend`: testes e build
- `e2e`: só roda se os dois passarem. Sobe o compose, roda os testes de integração, o `exemplos-curl.sh` e o seed, e confere se o front chega na API pelo proxy

## Exemplos de uso da API

A especificação completa está em [`api/openapi.yaml`](api/openapi.yaml) e pode ser vista em http://localhost:8081.

As respostas abaixo são reais, com o seed padrão já rodado e os comandos executados nesta ordem. Só quebrei as linhas do JSON para facilitar a leitura.

### Gravar um evento (201)

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"event_id":"c0a8012e-5b7d-4e1f-9a3c-2f6d8e4b1a70","developer_id":"dev-123","tool":"copilot","quantity":40,"cost_usd":1.6,"timestamp":"2026-12-26T14:00:00Z"}'
```

```json
{
  "event_id": "c0a8012e-5b7d-4e1f-9a3c-2f6d8e4b1a70",
  "developer_id": "dev-123",
  "tool": "copilot",
  "quantity": 40,
  "cost_usd": 1.6,
  "timestamp": "2026-12-26T14:00:00Z"
}
```

### Evento duplicado (409)

Repetindo o comando acima:

```json
{ "error": "evento já existe" }
```

### Evento inválido (400, com todos os erros de uma vez)

```bash
curl -i -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"event_id":"abc","developer_id":"dev-123","tool":"chatgpt","quantity":0,"timestamp":"15/12/2026"}'
```

```json
{
  "errors": [
    { "field": "event_id", "message": "deve ser um UUID válido" },
    { "field": "tool", "message": "deve ser um de: devin, copilot, bedrock" },
    { "field": "quantity", "message": "deve ser maior que 0" },
    { "field": "cost_usd", "message": "é obrigatório" },
    { "field": "timestamp", "message": "deve estar no formato ISO-8601, ex.: 2026-12-15T10:30:00Z" }
  ]
}
```

### Listar eventos, do mais recente para o mais antigo (200)

```bash
curl -i "http://localhost:8080/developers/dev-123/events?limit=2"
```

```json
{
  "items": [
    {
      "event_id": "c0a8012e-5b7d-4e1f-9a3c-2f6d8e4b1a70",
      "developer_id": "dev-123",
      "tool": "copilot",
      "quantity": 40,
      "cost_usd": 1.6,
      "timestamp": "2026-12-26T14:00:00Z"
    },
    {
      "event_id": "ca4646d1-5092-4166-99bd-e669fced870f",
      "developer_id": "dev-123",
      "tool": "bedrock",
      "quantity": 510000,
      "cost_usd": 1.53,
      "timestamp": "2026-12-22T19:00:00Z"
    }
  ]
}
```

### Resumo do mês (200)

```bash
curl -i "http://localhost:8080/developers/dev-123/summary?month=2026-12"
```

```json
{
  "developer_id": "dev-123",
  "month": "2026-12",
  "total_cost_usd": 35.06,
  "total_events": 4,
  "by_tool": {
    "bedrock": { "quantity": 510000, "cost_usd": 1.53, "events": 1 },
    "copilot": { "quantity": 135, "cost_usd": 5.4, "events": 2 },
    "devin": { "quantity": 12.5, "cost_usd": 28.13, "events": 1 }
  },
  "last_activity": "2026-12-26T14:00:00Z"
}
```

### Mês em formato inválido (400)

```bash
curl -i "http://localhost:8080/developers/dev-123/summary?month=abc"
```

```json
{ "error": "month deve estar no formato YYYY-MM" }
```

### Developer sem dados (404)

```bash
curl -i http://localhost:8080/developers/ninguem/events
```

```json
{ "error": "nenhum evento para esse developer" }
```

### Lista de developers (200)

```bash
curl -i http://localhost:8080/developers
```

```json
{ "items": ["dev-123", "dev-456", "dev-789"] }
```

### Saúde (200, ou 503 se o DynamoDB não responder em 2 segundos)

```bash
curl -i http://localhost:8080/health
```

```json
{ "status": "ok" }
```

## Modelagem do DynamoDB

Uma tabela só, `events`, com partition key `developer_id` e sort key `sk`, as duas do tipo string. Ela guarda dois tipos de item:

| Item                        | `developer_id` (PK) | `sk` (SK)                                                   | Outros atributos                                                  |
| --------------------------- | --------------------- | ------------------------------------------------------------- | ----------------------------------------------------------------- |
| Evento                      | `dev-123`           | `2026-12-15T10:30:00Z#40a7144d-e0b6-4f69-80b8-8a60ec206b28` | `event_id`, `tool`, `quantity`, `cost_usd`, `timestamp` |
| Nome na lista de developers | `DEVELOPERS`        | `dev-123`                                                   | nenhum                                                            |

A SK do evento é o timestamp em UTC, um `#` e o `event_id`.

| Consulta do enunciado                         | Como é atendida                                                                                                         |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ |
| 1. Gravar um evento                           | `PutItem` com a condição `attribute_not_exists(sk)`. Se a chave já existe, o DynamoDB recusa e a API responde 409 |
| 2. Eventos do mais recente para o mais antigo | `Query` pela PK com `ScanIndexForward=false` e `Limit`                                                             |
| 3. Eventos de um mês                         | `Query` pela PK com `begins_with(sk, "2026-12")`, lendo todas as páginas                                            |

O `GET /developers`, que é extra, também é uma `Query`, na partição `DEVELOPERS`. Nenhuma consulta usa `Scan`.

Por que essas chaves:

- As consultas 2 e 3 partem de um developer, então ele é a partition key.
- O DynamoDB devolve os itens ordenados pela SK. Com o timestamp na frente, sempre em UTC e com o mesmo tamanho, a ordem alfabética é a ordem do tempo. Não preciso ordenar nada na API.
- O mês é o começo do timestamp, por isso o `begins_with` lê só os eventos daquele mês.
- O `event_id` no fim evita que dois eventos do mesmo segundo se sobrescrevam. Se a SK fosse só ele, eu perderia a ordem e o filtro por mês.

Sobre a paginação: cada resposta de `Query` tem no máximo 1 MB. O resumo precisa de todos os eventos do mês, então usa o paginador do SDK até acabar. Sem isso, um mês grande daria um total menor que o real, e sem erro nenhum. A listagem não precisa, porque para em 100 itens.

## Arquitetura do código

```text
api/
  cmd/api/main.go        lê as variáveis, escolhe o repositório, registra as rotas e sobe o servidor
  internal/model/        Event e EventInput
  internal/handler/      HTTP: lê a requisição, escolhe o status, escreve o JSON e o log
  internal/service/      regras: Validate e Summarize, sem HTTP e sem banco
  internal/repository/   interface Repository, com uma versão em memória e uma DynamoDB
  openapi.yaml
frontend/                Angular
infra/localstack/        script que cria a tabela
scripts/                 seed, demo e exemplos de curl
```

As dependências vão em um sentido só: `main` → `handler` → `service` e `repository` → `model`. O handler conhece a interface `Repository`, não o DynamoDB. Por isso os testes de handler rodam com a versão em memória, sem subir nada.

No front:

- `app.ts` é a tela. Os estados carregando, erro e vazio são signals, e o template mostra um de cada vez. O 404 da API vira "vazio", não erro.
- `usage.ts` é o service com as chamadas HTTP e `model.ts` tem os tipos das respostas.
- `developer-select` é o campo de busca com lista e `month-picker` é o seletor de mês.
- `tool-unit.ts` é um pipe que mostra a unidade de cada ferramenta (ACUs, requisições ou tokens).

## Decisões

### Validação e respostas

- **`cost_usd` é obrigatório.** O enunciado só pede que seja maior ou igual a 0. Não quis que um custo esquecido virasse 0 sem ninguém perceber. No código ele é um ponteiro, porque `nil` (não veio) é diferente de 0 (veio zerado).
- **Timestamp só em RFC 3339, com hora e fuso.** `2026-12-15` também é ISO-8601, mas sem hora e fuso eu teria que adivinhar o momento do evento. O campo chega como texto e é convertido na validação, para o erro de formato entrar na lista com os outros.
- **`limit` fora de 1 a 100 devolve 400.** Ajustar para 100 em silêncio esconderia o erro de quem chamou.
- **404 para developer sem eventos**, na listagem e no resumo. No resumo vale também para um mês vazio.
- **`by_tool` só traz as ferramentas usadas no mês.** Os valores são arredondados em 6 casas no fim da soma, para tirar o ruído do float (`4.3999999999999995` vira `4.4`). Não usei 2 casas porque o custo de poucos tokens pode ser menor que 1 centavo.

### Datas

- **Mês e datas em UTC, na API e na tela.** Um evento de 30/11 às 22h em Brasília já é 1º de dezembro em UTC e conta em dezembro. A tela mostra "(UTC)" para a data exibida bater com o mês do resumo.

### Infra

- **Proxy no lugar de CORS.** O `ng serve` repassa `/developers` para a API ([`proxy.conf.mjs`](frontend/proxy.conf.mjs)). Para o navegador é tudo a mesma origem, e a API não precisa saber de onde vem o front.
- **`GET /developers` é um endpoint extra**, para a tela sugerir os nomes. A primeira versão fazia `Scan` na tabela inteira. Agora cada `POST` também grava o nome na partição `DEVELOPERS`, e a lista é uma `Query` só nela.
- **LocalStack fixo na 4.14.0.** A `latest` passou a exigir token de conta em março de 2026, e isso quebraria o `docker compose up` sem passo manual.
- **`net/http` sem framework.** Desde o Go 1.22 o roteador padrão aceita método e parâmetro na rota (`GET /developers/{developer_id}/events`), e com 5 rotas não senti falta de mais nada. O `go.mod` pede Go 1.27, a versão que instalei para o case.
- **Logs em JSON com `slog`.** Cada requisição registra método, rota, status e duração. Em erro 500 a causa vai para o log e o cliente recebe só "erro interno".
- **Timeouts e graceful shutdown.** Um cliente lento não prende conexão para sempre, e no `docker compose stop` a API termina as requisições em andamento antes de sair (até 10 s).
- **Imagem da API em dois estágios.** A final tem só o binário, sem shell e sem root, com 32 MB.

## Limitações

- **O 409 só pega o reenvio idêntico.** A chave é developer + timestamp + `event_id`. Se o mesmo `event_id` vier com outro horário ou outro developer, a chave muda e o evento é gravado de novo. Para resolver, eu gravaria também um item só com o `event_id` e recusaria se ele já existisse.
- **`DEVELOPERS` é um nome reservado.** A API aceita um evento com esse `developer_id`, e ele se mistura com a lista de nomes. Faltou recusar na validação.
- **O front roda com `ng serve`**, que é um servidor de desenvolvimento. Em produção seria o build estático em um nginx.

## O que eu faria com mais tempo

- paginação com `next_token` e botão "carregar mais" (hoje a tela mostra os 20 mais recentes)
- autenticação: hoje qualquer um vê o consumo de qualquer pessoa
- resumo pré-calculado por mês, para não somar tudo a cada consulta
- fuso configurável, com um parâmetro `tz` e consulta por intervalo (`BETWEEN`) no lugar do prefixo

## Como usei IA


## Uso de IA no projeto

Minha principal ferramenta de IA foi o Claude Code, presente em todas as etapas: do planejamento pessoal aos testes e à revisão do código.

### Planejamento e estudos

Comecei usando a ferramenta para mapear o que eu já sabia sobre cada tecnologia do projeto. A partir disso, montei um plano de estudos baseado em comparações com tecnologias que eu já dominava melhor (ex.: C → Go).

O resultado foi um planejamento que fazia sentido para mim: pude dedicar mais tempo ao que conhecia menos e otimizar todo o processo.

### Desenvolvimento

Durante o desenvolvimento, a IA atuou principalmente como **tutora**, me ajudando a:

- instalar as ferramentas necessárias;
- esquematizar o código, construindo os pseudocódigos junto comigo;
- acertar a sintaxe do que eu ainda não conhecia.

Para ganhar tempo, também deleguei a ela **tarefas completas**, mas só em partes menos críticas e que eu já dominava razoavelmente, como:

- os scripts de exemplo e de demo;
- o CSS do app.

### Revisão da API

A IA foi fundamental na revisão completa da API. Com ela, encontrei erros silenciosos: falhas que não quebravam a aplicação, mas prejudicavam o uso e geravam confusão.

### Documentação

Por fim, a IA também foi **revisora** da documentação, me ajudando a escrever com clareza e a garantir que nenhum ponto importante ficasse de fora.
