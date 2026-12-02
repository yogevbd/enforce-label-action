FROM node:26.14.0-alpine

WORKDIR /app
COPY . .

ENTRYPOINT ["node", "/app/dist/main.js"]
