-- What someone said about a suggestion: liked, not for me, or hide it.
create table feedback (
    user_id bigint not null references users(id) on delete cascade,
    kind text not null,
    tmdb_id int not null,
    verdict text not null check (verdict in ('like', 'dislike', 'hide')),
    given_at timestamptz not null default now(),
    primary key (user_id, kind, tmdb_id)
);
