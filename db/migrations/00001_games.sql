-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION valid_board(board jsonb, side integer) RETURNS boolean
LANGUAGE sql IMMUTABLE STRICT AS $$
    SELECT CASE WHEN jsonb_typeof(board) <> 'array' THEN false
        ELSE jsonb_array_length(board) = side AND NOT EXISTS (
            SELECT FROM jsonb_array_elements(board) AS rows_of_board(line)
            WHERE CASE WHEN jsonb_typeof(line) <> 'array' THEN true
                ELSE jsonb_array_length(line) <> side OR EXISTS (
                    SELECT FROM jsonb_array_elements(line) AS cells(cell)
                    WHERE cell NOT IN ('""'::jsonb, '"X"'::jsonb, '"O"'::jsonb)
                )
            END
        )
    END;
$$;
-- +goose StatementEnd

CREATE TABLE games (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{32}$'),
    rematch_of text REFERENCES games(id) ON DELETE SET NULL CHECK (rematch_of <> id),
    size smallint NOT NULL CHECK (size BETWEEN 3 AND 5),
    difficulty text NOT NULL CHECK (difficulty IN ('easy', 'hard')),
    first_mark text NOT NULL CHECK (first_mark IN ('X', 'O')),
    board jsonb NOT NULL CHECK (valid_board(board, size)),
    turn text NOT NULL CHECK (turn IN ('X', 'O')),
    status text NOT NULL DEFAULT 'playing' CHECK (status IN ('playing', 'complete')),
    winner text CHECK (winner IN ('X', 'O', 'draw')),
    version bigint NOT NULL DEFAULT 0 CHECK (version >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CHECK ((status = 'complete') = (winner IS NOT NULL)),
    UNIQUE (id, size)
);

CREATE INDEX games_expiry ON games (expires_at) WHERE status = 'playing';
CREATE INDEX games_rematches ON games (rematch_of) WHERE rematch_of IS NOT NULL;

CREATE TABLE game_players (
    game_id text NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    mark text NOT NULL CHECK (mark IN ('X', 'O')),
    kind text NOT NULL CHECK (kind IN ('guest', 'computer')),
    PRIMARY KEY (game_id, mark)
);

-- The composite keys keep each move within its own board and participants.
CREATE TABLE moves (
    game_id text NOT NULL,
    size smallint NOT NULL,
    ply smallint NOT NULL CHECK (ply BETWEEN 1 AND size * size),
    mark text NOT NULL,
    row_index smallint NOT NULL CHECK (row_index >= 0 AND row_index < size),
    col_index smallint NOT NULL CHECK (col_index >= 0 AND col_index < size),
    played_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (game_id, ply),
    UNIQUE (game_id, row_index, col_index),
    FOREIGN KEY (game_id, size) REFERENCES games(id, size) ON DELETE CASCADE,
    FOREIGN KEY (game_id, mark) REFERENCES game_players(game_id, mark) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE moves;
DROP TABLE game_players;
DROP TABLE games;
DROP FUNCTION valid_board(jsonb, integer);
