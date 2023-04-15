-- What the onboarding asks, kept per user and used for suggestions.
create table profiles (
    user_id bigint primary key references users(id) on delete cascade,
    languages text[] not null default '{}',
    genres int[] not null default '{}',
    kinds text[] not null default '{}',
    moods text[] not null default '{}',
    time_per_day text not null default '',
    onboarded_at timestamptz,
    updated_at timestamptz not null default now()
);
