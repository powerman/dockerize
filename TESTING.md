# Testing

Integration tests are skipped unless these variables are set:

- `DOCKERIZE_TEST_MYSQL_URL` is the URL of a MySQL server.
- `DOCKERIZE_TEST_POSTGRES_URL` is the URL of a PostgreSQL server.

Each of them enables only the test which uses its server.
The tests only connect to the database from the URL, so its user needs no other privileges.

To run them with MySQL and PostgreSQL from `docker-compose.yml`:

1. Install [mise](https://mise.jdx.dev/getting-started.html).
2. Add `mise.local.toml` to your global git ignore (by default it is `~/.config/git/ignore`),
   because this file contains only your own settings.
3. Create `mise.local.toml` with any free ports:

   ```toml
   [env]
   _dockerize_mysql_addr_port = '13306'
   _dockerize_postgres_addr_port = '15432'
   DOCKERIZE_TEST_MYSQL_URL = 'mysql://{{env._dockerize_mysql_auth_login}}:{{env._dockerize_mysql_auth_pass}}@127.0.0.1:{{env._dockerize_mysql_addr_port}}/{{env._dockerize_mysql_db_name}}'
   DOCKERIZE_TEST_POSTGRES_URL = 'postgres://{{env._dockerize_postgres_auth_login}}:{{env._dockerize_postgres_auth_pass}}@127.0.0.1:{{env._dockerize_postgres_addr_port}}/{{env._dockerize_postgres_db_name}}'
   ```

4. Start the servers:

   ```bash
   mise x -- docker compose up -d
   ```
