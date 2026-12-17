# Portal67

Portal67 is an academic portal prototype. To run the backend locally, start Docker with Compose v2.24.7 or newer and run these commands from the repository root.

```sh
cd src/backend
docker compose up --build -d
```

Docker starts PostgreSQL, Redis and the API services. The first run creates the signing keys and loads sample data automatically. No `.env` file is required.

Open [http://127.0.0.1:8080/api/ready](http://127.0.0.1:8080/api/ready). When you see `{"status":"ready"}`, the backend is running. You can now [try the API](http://127.0.0.1:8080/api/docs).

If the API stays unavailable, see [startup troubleshooting](src/backend/README.md#if-the-api-doesnt-start).
