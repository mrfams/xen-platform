# Xen Admin web container. Build from the repo root:
#   docker build -f apps/admin/Dockerfile \
#     --build-arg NEXT_PUBLIC_ADMIN_API_URL=https://admin-api.example.com -t xeem-admin .
FROM node:22-alpine AS build
WORKDIR /app
ARG NEXT_PUBLIC_ADMIN_API_URL=""
ENV NEXT_PUBLIC_ADMIN_API_URL=$NEXT_PUBLIC_ADMIN_API_URL NEXT_TELEMETRY_DISABLED=1
COPY apps/admin/package.json apps/admin/package-lock.json* ./
RUN npm ci --no-audit --no-fund || npm install --no-audit --no-fund
COPY apps/admin/ ./
RUN npm run build

FROM node:22-alpine
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3100
WORKDIR /app
COPY --from=build /app/package.json ./package.json
COPY --from=build /app/node_modules ./node_modules
COPY --from=build /app/.next ./.next
COPY --from=build /app/public ./public
USER node
EXPOSE 3100
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3100/ || exit 1
CMD ["npm", "start", "--", "-p", "3100"]
