-- Named lists of titles a person keeps: "Best Telugu thrillers", and so on.
create table collections (
    id bigserial primary key,
    user_id bigint not null references users(id) on delete cascade,
    name text not null,
    description text not null default '',
    public boolean not null default false,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create index collections_user on collections(user_id, updated_at desc);

create table collection_items (
    collection_id bigint not null references collections(id) on delete cascade,
    kind text not null,
    tmdb_id int not null,
    position int not null,
    added_at timestamptz not null default now(),
    primary key (collection_id, kind, tmdb_id)
);
