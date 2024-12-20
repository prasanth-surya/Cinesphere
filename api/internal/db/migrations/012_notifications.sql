-- In-app notifications, each kind switchable, never the same one twice.
create table notifications (
    id bigserial primary key,
    user_id bigint not null references users(id) on delete cascade,
    kind text not null,
    actor_id bigint not null default 0,
    title_kind text not null default '',
    tmdb_id int not null default 0,
    text text not null,
    link text not null default '',
    created_at timestamptz not null default now(),
    read_at timestamptz,
    unique (user_id, kind, actor_id, title_kind, tmdb_id)
);

create index notifications_user on notifications(user_id, created_at desc);

alter table users
    add column notify_social boolean not null default true,
    add column notify_releases boolean not null default true;
