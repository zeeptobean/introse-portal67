# Run the Portal67 backend

Start Docker and run this command in `src/backend`.

```sh
docker compose up --build -d
```

Compose sets up the database, sample records, Redis and signing keys automatically. You can leave `.env` out.

Open [the readiness endpoint](http://127.0.0.1:8080/api/ready). Once it returns `{"status":"ready"}`, open [the API reference](http://127.0.0.1:8080/api/docs) to try a request.

See [account administration and security](admin.md) for administrator operations.

See [registration seat recovery](registration.md) for the registration upgrade and replay procedure.

## Run only PostgreSQL, Redis and migrations

From `src/backend`, run the infrastructure file on its own to skip the API services.

```sh
docker compose -f compose.infra.yaml up --build -d
docker compose -f compose.infra.yaml ps -a
```

Wait for `db` and `redis-v2` to be healthy and `migrate-v2` to exit with code 0. PostgreSQL listens on `127.0.0.1:5432` by default. Redis is available inside the Compose network at `redis-v2:6379`.

The backend includes this file and shares its volumes. Run `docker compose up --build -d` to add the API services, or `docker compose -f compose.infra.yaml down` to stop an infrastructure-only run.

## If the API doesn't start

**Port already in use.** Set `GATEWAY_PORT` or `POSTGRES_PORT` in `src/backend/.env` to a free port, then rerun the startup command. For example, `GATEWAY_PORT=8081` moves the readiness check to [http://127.0.0.1:8081/api/ready](http://127.0.0.1:8081/api/ready).

**API still unavailable.** Check which container failed and read its latest logs.

```sh
docker compose ps -a
docker compose logs --tail=50
```

`migrate-v2` should exit with code 0 after it finishes setting up the database.
