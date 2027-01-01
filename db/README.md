# PostgreSQL development

Run these commands from the repository root. The optional database profile prepares storage for the next backend change. Gameplay still uses memory. Install Goose v3 and start a local database with a private password saved in your ignored .env file as POSTGRES_PASSWORD. Keep the same password for the lifetime of the volume.

```sh
docker compose up -d --wait postgres
# Export the same POSTGRES_PASSWORD in this shell first.
export PGPASSWORD="${POSTGRES_PASSWORD:?set the database password}"
goose -dir db/migrations postgres "host=127.0.0.1 port=${POSTGRES_PORT:-5432} user=game dbname=tiktaktoe sslmode=disable" up
docker compose --profile db down
```

Use the same POSTGRES_PORT in Compose and your shell if overriding 5432. The named volume survives shutdown. Goose down drops the tables and their history. Test migrations on a disposable database with `bash test-schema.sh` (Docker Compose v2 and Go required).

## Current and planned behaviour

The in-memory server resets the existing game on `POST /api/games/{id}/restart`. Its idle timeout applies to both active and completed games.

When the PostgreSQL repository is connected, restart must create a new game, set `rematch_of` to the previous ID and return the new ID to the client. This lets the first move reuse ply 1 without overwriting history. The client must use the returned ID for subsequent requests.

The planned PostgreSQL cleanup will expire only idle games with status `playing`. Completed games will remain available for history without automatic expiry. This is why the expiry index excludes completed games. This migration schedules no cleanup.

## Data integrity

The database checks for a square board of the configured size and accepts only empty strings, X and O as cells. Moves use one-based ply numbers and zero-based coordinates. The engine owns move legality, win detection and turn order. The database enforces participant membership, unique cells and move numbers, and board bounds. The next repository change will update the snapshot and insert the move together, checking the previous version.
