CREATE TABLE activity (
    installation TEXT NOT NULL,
    day TEXT NOT NULL,
    version TEXT NOT NULL,
    first_seen INTEGER NOT NULL CHECK (first_seen IN (0, 1)),
    PRIMARY KEY (installation, day)
) WITHOUT ROWID;

CREATE INDEX activity_day ON activity(day);
