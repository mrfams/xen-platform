# Xeem agent container. Build from the repo root:
#   docker build -f apps/agent/Dockerfile -t xeem-agent .
FROM node:26-alpine AS build
WORKDIR /app
COPY apps/agent/package.json apps/agent/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY apps/agent/tsconfig.json ./
COPY apps/agent/src ./src
RUN npm run build

FROM node:26-alpine
ENV NODE_ENV=production
WORKDIR /app
COPY apps/agent/package.json apps/agent/package-lock.json ./
RUN npm ci --omit=dev --no-audit --no-fund && npm cache clean --force
COPY --from=build /app/dist ./dist
USER node
EXPOSE 8199
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8199/healthz || exit 1
CMD ["node", "dist/server.js"]
