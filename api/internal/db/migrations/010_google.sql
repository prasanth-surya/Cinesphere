-- Sign in with Google: the account may have a Google id, a password, or both.
alter table users
    add column google_sub text unique,
    add column picture text not null default '',
    alter column password_hash set default '';
