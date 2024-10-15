-- Social, private by default: a username and a public switch on the
-- account, who follows whom, who blocked whom, and reactions on reviews.
alter table users
    add column username text unique,
    add column bio text not null default '',
    add column public boolean not null default false,
    add column share_activity boolean not null default false;

create table follows (
    follower_id bigint not null references users(id) on delete cascade,
    followed_id bigint not null references users(id) on delete cascade,
    followed_at timestamptz not null default now(),
    primary key (follower_id, followed_id),
    check (follower_id <> followed_id)
);

create index follows_followed on follows(followed_id);

create table blocks (
    blocker_id bigint not null references users(id) on delete cascade,
    blocked_id bigint not null references users(id) on delete cascade,
    blocked_at timestamptz not null default now(),
    primary key (blocker_id, blocked_id)
);

create table review_likes (
    user_id bigint not null references users(id) on delete cascade,
    author_id bigint not null references users(id) on delete cascade,
    kind text not null,
    tmdb_id int not null,
    liked_at timestamptz not null default now(),
    primary key (user_id, author_id, kind, tmdb_id)
);

create table reports (
    id bigserial primary key,
    reporter_id bigint not null references users(id) on delete cascade,
    about_id bigint not null references users(id) on delete cascade,
    kind text not null,
    tmdb_id int not null default 0,
    reason text not null,
    reported_at timestamptz not null default now()
);
