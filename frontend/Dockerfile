# imagem com Node para rodar o servidor de desenvolvimento do Angular
FROM node:24-alpine

WORKDIR /app

# não pergunta sobre analytics dentro do container
ENV NG_CLI_ANALYTICS=false

# baixa as dependências antes de copiar o código, para aproveitar o cache
COPY package.json package-lock.json ./
RUN npm ci

COPY . .

EXPOSE 4200

CMD ["npx", "ng", "serve", "--host", "0.0.0.0"]