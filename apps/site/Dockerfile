# Landing site image: the static Astro build served by nginx.
# Build from the repository root (the site uses the shared API client):
#   docker build -f apps/site/Dockerfile -t legio-site .
FROM node:24-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
COPY apps/site/package.json apps/site/
COPY apps/web/package.json apps/web/
COPY packages/api-client/package.json packages/api-client/
RUN npm ci
COPY packages ./packages
COPY apps/site ./apps/site
# Build-time switches; see apps/site/src/config.ts.
ARG SITE_URL=http://localhost:4321
ARG PUBLIC_SITE_PUBLISHED=false
ARG PUBLIC_RU_ENABLED=true
ENV SITE_URL=$SITE_URL \
    PUBLIC_SITE_PUBLISHED=$PUBLIC_SITE_PUBLISHED \
    PUBLIC_RU_ENABLED=$PUBLIC_RU_ENABLED
RUN npm run build --workspace @sparmetric/site

# Runs as a non-root user and listens on 8080.
FROM nginxinc/nginx-unprivileged:1.29-alpine
COPY apps/site/deploy/nginx.conf /etc/nginx/conf.d/default.conf
COPY apps/site/deploy/headers.conf /etc/nginx/snippets/headers.conf
COPY --from=build /src/apps/site/dist /usr/share/nginx/html
EXPOSE 8080
