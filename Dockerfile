FROM node:24-alpine AS builder

WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM node:24-alpine

WORKDIR /src
COPY --from=builder /src/package.json ./
COPY --from=builder /src/.output ./.output

# Expose the app port
EXPOSE 3000
ENV NODE_ENV=production
ENV HOST=0.0.0.0

CMD [ "npm", "start" ]
