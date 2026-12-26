FROM node:26-alpine AS build
# pnpm version is pinned in package.json (packageManager); corepack is no longer shipped with Node.
RUN npm install --global pnpm@12.10.1
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
# The /api rewrite target is baked into the build.
ARG BACKEND_URL=http://backend:8080
ENV BACKEND_URL=$BACKEND_URL
# The radar images belong to Valve and must not get into the published image, not even
# from the working directory of whoever builds it (docs/radar-data.md).
RUN mv public/radar /radar 2>/dev/null || mkdir /radar; mkdir -p public && pnpm build

# The published image. It has no radar images and downloads them when it starts.
FROM node:26-alpine AS release
WORKDIR /app
ENV NODE_ENV=production
ENV HOSTNAME=0.0.0.0
ENV PORT=3000
RUN adduser -D -u 10001 app
COPY --from=build --chown=app /app/.next/standalone ./
COPY --from=build --chown=app /app/.next/static ./.next/static
COPY --from=build --chown=app /app/public ./public
COPY --from=build --chown=app /app/radars.json ./
COPY --from=build --chown=app /app/scripts/fetch-radars.ts ./scripts/
COPY --from=build --chown=app /app/src/lib/radar/fetch-radars.ts ./src/lib/radar/
# The directory belongs to app, and so does a new volume that is mounted there.
RUN install -d -o app -g app public/radar
USER app
EXPOSE 3000
# Images that are already there are only checked, which needs no network.
CMD ["sh", "-c", "node scripts/fetch-radars.ts && exec node server.js"]

# The image for development and the CI, with the radar images. Never publish it.
FROM release AS local
COPY --from=build --chown=app /radar ./public/radar
RUN node scripts/fetch-radars.ts
