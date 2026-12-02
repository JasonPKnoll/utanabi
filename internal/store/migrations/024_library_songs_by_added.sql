-- The library's default order, newest first, read straight from an index: a page of the songs list stops after the
-- rows it shows, instead of sorting the whole library each time. Measured with 20,000 songs in one library
-- (songpage_bench_integration_test.go), it takes the first page from about 30 ms to a few.
CREATE INDEX library_songs_by_added ON library_songs (owner, added_at, song_id);
