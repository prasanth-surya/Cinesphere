-- The rest of the onboarding: favourite titles, how someone likes a story
-- told, what they usually reach for, and what to keep away.
alter table profiles
    add column styles text[] not null default '{}',
    add column runtime text not null default '',
    add column era text not null default '',
    add column reach text not null default '',
    add column audio text not null default '',
    add column show_status text not null default '',
    add column avoid_genres int[] not null default '{}';

create table favourites (
    user_id bigint not null references users(id) on delete cascade,
    kind text not null,
    tmdb_id int not null,
    added_at timestamptz not null default now(),
    primary key (user_id, kind, tmdb_id)
);
