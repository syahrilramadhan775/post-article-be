# Database migrations

Migration files are intentionally separated by SQL dialect. Run only the directory matching `DB_DRIVER`.

Install the golang-migrate CLI: https://github.com/golang-migrate/migrate/tree/master/cmd/migrate

Examples:

```bash
migrate -path migrations/mysql -database 'mysql://article_user:article_password@tcp(127.0.0.1:1501)/article' up
migrate -path migrations/postgres -database 'postgres://article_user:article_password@127.0.0.1:1500/article?sslmode=disable' up
migrate -path migrations/mariadb -database 'mysql://article_user:article_password@tcp(127.0.0.1:1502)/article' up
```

The schema follows the assessment's `posts` table and fields. The `status` value is validated by the application as `publish`, `draft`, or `thrash`.
