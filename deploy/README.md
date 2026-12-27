# Portal67 deployment

These instructions deploy Portal67 on a Docker host. Run the commands from the 
repository root. The current configuration uses `portal67.vuhieu.id.vn` domain name proxied through
Cloudflare to be served HTTPS on port `62367`

## First setup

1.  From the repository root, obtain the initial Let's Encrypt certificate.
    The standalone challenge needs to receive HTTP traffic on port 80:

    ```sh
    docker compose -f deploy/compose.certbot.yaml run --rm --service-ports certbot
    ```

    Wait for Certbot to report success before starting the proxy. The
    certificate and private key are stored under `deploy/certbot/conf`.

2.  Setup .env
    On the frontend .env, set BACKEND_URL to the domain url
    ```
    BACKEND_URL=https://portal67.vuhieu.id.vn/
    ```
    On the backend .env, set CORS_ALLOWED_ORIGINS to the domain url and other
    domains you wish to have access to the /api endpoint
    ```
    CORS_ALLOWED_ORIGINS=https://portal67.vuhieu.id.vn
    ```

## Subsequent starts

After the initial certificate has been issued, start the deployment with:

```sh
docker compose up --build -d
```

## Certificate renewal

The Compose configuration does not run automatic certificate renewal. Renew
manually while port 80 is reachable:

```sh
docker compose -f deploy/compose.certbot.yaml run --rm --service-ports certbot renew
docker compose restart nginx-proxy
```