-- Names that arrived all in lower case get their capitals.
update users set name = initcap(name) where name = lower(name) and name <> '';
