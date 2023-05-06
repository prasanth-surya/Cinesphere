create table watchlist (
    user_id bigint not null references users(id) on delete cascade,
    kind text not null,
    tmdb_id int not null,
    added_at timestamptz not null default now(),
    watched_at timestamptz,
    primary key (user_id, kind, tmdb_id)
);

create table ratings (
    user_id bigint not null references users(id) on delete cascade,
    kind text not null,
    tmdb_id int not null,
    stars smallint not null check (stars between 1 and 5),
    note text not null default '',
    rated_at timestamptz not null default now(),
    primary key (user_id, kind, tmdb_id)
);
