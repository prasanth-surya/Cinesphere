-- Each time someone asks "what should I watch", the answers and the picks.
create table suggestions (
    id bigserial primary key,
    user_id bigint not null references users(id) on delete cascade,
    asked_at timestamptz not null default now(),
    answers jsonb not null,
    picks jsonb not null
);

create index suggestions_user_asked on suggestions(user_id, asked_at desc);
