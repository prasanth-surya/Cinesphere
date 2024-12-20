-- Age certificates, read once per title and kept, so safe mode can hide
-- what is rated for adults without asking every time.
alter table titles
    add column certification text not null default '',
    add column cert_at timestamptz;
