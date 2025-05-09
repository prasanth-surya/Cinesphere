-- Unrated titles are now judged by their keywords as well; the ones
-- cached as plain unrated get looked at again.
update titles set cert_at = null where certification = '';
