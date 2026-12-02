FROM node:26.14.0-slim

WORKDIR /app
COPY . .

ENTRYPOINT ["node", "/app/dist/main.js"]
