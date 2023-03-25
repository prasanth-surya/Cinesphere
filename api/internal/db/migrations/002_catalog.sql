create table genres (
    kind text not null,
    id int not null,
    name text not null,
    primary key (kind, id)
);

create table languages (
    code text primary key,
    english_name text not null,
    name text not null
);

-- A cache of what TMDB told us about a title, so pages and lists do not
-- ask again for every view.
create table titles (
    kind text not null,
    tmdb_id int not null,
    title text not null,
    original_title text not null,
    original_language text not null,
    overview text not null,
    poster_path text not null,
    backdrop_path text not null,
    release_date text not null,
    genre_ids int[] not null,
    popularity double precision not null,
    vote_average double precision not null,
    vote_count int not null,
    fetched_at timestamptz not null default now(),
    primary key (kind, tmdb_id)
);
