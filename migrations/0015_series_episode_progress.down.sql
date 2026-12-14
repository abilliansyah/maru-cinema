DROP TABLE IF EXISTS series_episode_progress;

ALTER TABLE watch_history
    DROP COLUMN episode_number,
    DROP COLUMN season_number;
