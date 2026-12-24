FROM node:26-alpine AS build
# pnpm version is pinned in package.json (packageManager); corepack is no longer shipped with Node.
RUN npm install --global pnpm@12.10.1
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
# The radar images belong to Valve and are not part of the repository (docs/radar-data.md).
RUN pnpm fetch:radars
# The /api rewrite target is baked into the build.
ARG BACKEND_URL=http://backend:8080
ENV BACKEND_URL=$BACKEND_URL
RUN pnpm build

FROM node:26-alpine
WORKDIR /app
ENV NODE_ENV=production
ENV HOSTNAME=0.0.0.0
ENV PORT=3000
RUN adduser -D -u 10001 app
COPY --from=build --chown=app /app/.next/standalone ./
COPY --from=build --chown=app /app/.next/static ./.next/static
COPY --from=build --chown=app /app/public ./public
USER app
EXPOSE 3000
CMD ["node", "server.js"]
