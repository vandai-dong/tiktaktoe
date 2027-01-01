#!/usr/bin/env bash
# Use a separate project and a random host port. Never migrate the developer database.
set -euo pipefail
cd "$(dirname "$0")"
export POSTGRES_PASSWORD="$(openssl rand -hex 24)" POSTGRES_PORT=0
project="schema-$(openssl rand -hex 8)"
dc() { docker compose -p "$project" -f compose.yaml --profile db "$@"; }
trap 'dc down -v' EXIT
dc up -d --wait --wait-timeout 90 postgres
address=$(dc port postgres 5432)
export PGPASSWORD="$POSTGRES_PASSWORD"
goose() {
  go run -tags='no_clickhouse no_mssql no_mysql no_sqlite3 no_vertica no_ydb no_libsql' \
    github.com/pressly/goose/v3/cmd/goose@v3.24.3 -dir db/migrations postgres \
    "host=127.0.0.1 port=${address##*:} user=game dbname=tiktaktoe sslmode=disable" "$@"
}
goose up
goose down
goose up
dc exec -T postgres psql -X -v ON_ERROR_STOP=1 -U game tiktaktoe <<'SQL'
DO $$
DECLARE
    invalid_board jsonb;
    original text := repeat('a', 32);
    replay text := repeat('b', 32);
BEGIN
    INSERT INTO games (id, size, difficulty, first_mark, board, turn, expires_at)
    VALUES (original, 3, 'easy', 'X', '[["X","",""],["","",""],["","",""]]', 'O', now() + interval '1 hour');
    FOREACH invalid_board IN ARRAY ARRAY[
        'null'::jsonb,
        '[1,"zz",null]'::jsonb,
        '[["",""],["","",""],["","",""]]'::jsonb,
        '[["","","",""],["","",""],["","",""]]'::jsonb,
        '[[null,"",""],["","",""],["","",""]]'::jsonb,
        '[["Z","",""],["","",""],["","",""]]'::jsonb
    ] LOOP
        BEGIN
            UPDATE games SET board = invalid_board WHERE id = original;
            RAISE EXCEPTION 'accepted invalid board %', invalid_board;
        EXCEPTION WHEN check_violation THEN NULL;
        END;
    END LOOP;
    INSERT INTO game_players VALUES (original, 'X', 'computer'), (original, 'O', 'guest');
    INSERT INTO moves VALUES (original, 3, 1, 'X', 0, 0);
    INSERT INTO games (id, rematch_of, size, difficulty, first_mark, board, turn, expires_at)
    VALUES (replay, original, 3, 'hard', 'O', '[["","",""],["","",""],["","",""]]', 'O', now() + interval '1 hour');
    BEGIN
        INSERT INTO moves VALUES (original, 3, 2, 'O', 0, 0);
        RAISE EXCEPTION 'accepted duplicate cell';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO moves VALUES (original, 3, 1, 'O', 1, 1);
        RAISE EXCEPTION 'accepted duplicate move number';
    EXCEPTION WHEN unique_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO moves VALUES (replay, 3, 1, 'O', 1, 1);
        RAISE EXCEPTION 'accepted player from another game';
    EXCEPTION WHEN foreign_key_violation THEN NULL;
    END;
    BEGIN
        INSERT INTO moves VALUES (original, 3, 2, 'O', 3, 0);
        RAISE EXCEPTION 'accepted out-of-bounds move';
    EXCEPTION WHEN check_violation THEN NULL;
    END;
    INSERT INTO game_players VALUES (replay, 'O', 'guest');
    INSERT INTO moves VALUES (replay, 3, 1, 'O', 0, 0);
    IF (SELECT count(*) FROM moves WHERE ply = 1 AND game_id IN (original, replay)) <> 2 THEN
        RAISE EXCEPTION 'rematch did not preserve both opening moves';
    END IF;
    DELETE FROM games WHERE id = replay;
    IF (SELECT count(*) FROM moves WHERE game_id = original) <> 1 THEN
        RAISE EXCEPTION 'lost original history';
    END IF;
END $$;
SQL
