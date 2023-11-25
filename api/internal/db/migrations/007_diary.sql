-- The diary: every time something was watched, with words to keep.
create table diary (
    id bigserial primary key,
    user_id bigint not null references users(id) on delete cascade,
    kind text not null,
    tmdb_id int not null,
    watched_on date not null default current_date,
    note text not null default '',
    created_at timestamptz not null default now()
);

create index diary_user_watched on diary(user_id, watched_on desc, id desc);

-- A review sits beside the rating, one per title, public only when asked.
alter table ratings
    add column review text not null default '',
    add column spoilers boolean not null default false,
    add column public boolean not null default false;

-- Where someone is in a show.
create table episode_progress (
    user_id bigint not null references users(id) on delete cascade,
    tmdb_id int not null,
    season int not null,
    episode int not null,
    watched_at timestamptz not null default now(),
    primary key (user_id, tmdb_id, season, episode)
);

create table show_status (
    user_id bigint not null references users(id) on delete cascade,
    tmdb_id int not null,
    status text not null check (status in ('watching', 'paused', 'completed', 'dropped')),
    started_at timestamptz not null default now(),
    finished_at timestamptz,
    updated_at timestamptz not null default now(),
    primary key (user_id, tmdb_id)
);
