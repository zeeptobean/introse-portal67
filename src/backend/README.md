# Run the Portal67 backend

Start Docker and run this command in `src/backend`.

```sh
docker compose up --build -d
```

Compose sets up the database, sample records, Redis and signing keys automatically. You can leave `.env` out.

Open [the readiness endpoint](http://127.0.0.1:8080/api/ready). Once it returns `{"status":"ready"}`, open [the API reference](http://127.0.0.1:8080/api/docs) to try a request.

## If the API doesn't start

**Port already in use.** Set `GATEWAY_PORT` or `POSTGRES_PORT` in `src/backend/.env` to a free port, then rerun the startup command. For example, `GATEWAY_PORT=8081` moves the readiness check to [http://127.0.0.1:8081/api/ready](http://127.0.0.1:8081/api/ready).

**API still unavailable.** Check which container failed and read its latest logs.

```sh
docker compose ps -a
docker compose logs --tail=50
```

`migrate-v2` should exit with code 0 after it finishes setting up the database.
