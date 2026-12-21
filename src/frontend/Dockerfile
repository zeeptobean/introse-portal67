FROM node:22-alpine AS deps
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@10.33.0 --activate
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
RUN pnpm install --frozen-lockfile

FROM deps AS build
ARG ORIGIN=http://127.0.0.1:3000
ENV ORIGIN=${ORIGIN}
COPY . .
RUN pnpm build

FROM node:22-alpine AS runtime
WORKDIR /app
RUN corepack enable && corepack prepare pnpm@10.33.0 --activate
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
RUN pnpm install --prod --frozen-lockfile --ignore-scripts
COPY --from=build /app/build ./build
ENV HOST=0.0.0.0
ENV PORT=3000
ENV BACKEND_URL=http://gateway:8080
EXPOSE 3000
USER node
CMD ["node", "build/index.js"]
