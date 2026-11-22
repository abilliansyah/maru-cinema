-- 0005_update_seed_stream_urls.sql
-- Update initial 15 seed films with genuine IDLIX streaming endpoints

UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=inception-2010' WHERE slug = 'inception';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=interstellar-2014' WHERE slug = 'interstellar';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=the-dark-knight-2008' WHERE slug = 'the-dark-knight';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=pulp-fiction-1994' WHERE slug = 'pulp-fiction';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=fight-club-1999' WHERE slug = 'fight-club';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=the-matrix-1999' WHERE slug = 'the-matrix';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=parasite-2019' WHERE slug = 'parasite';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=the-shawshank-redemption-1994' WHERE slug = 'the-shawshank-redemption';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=the-godfather-1972' WHERE slug = 'the-godfather';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=forrest-gump-1994' WHERE slug = 'forrest-gump';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=the-lord-of-the-rings-the-return-of-the-king-2003' WHERE slug = 'the-lord-of-the-rings';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=gladiator-2000' WHERE slug = 'gladiator';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=avatar-2009' WHERE slug = 'avatar';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=avengers-endgame-2019' WHERE slug = 'avengers-endgame';
UPDATE films SET stream_url = 'https://z2.idlixku.com/api/watch/session/media?slug=joker-2019' WHERE slug = 'joker';

