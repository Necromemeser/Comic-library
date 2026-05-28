CREATE TABLE comics (
    id INTEGER PRIMARY KEY,
    url TEXT NOT NULL
);

CREATE TABLE keywords (
    id SERIAL PRIMARY KEY,
    keyword TEXT NOT NULL UNIQUE
);

CREATE TABLE comic_keywords (
    comic_id INTEGER NOT NULL,
    keyword_id INTEGER NOT NULL,

    PRIMARY KEY (comic_id, keyword_id),

    FOREIGN KEY (comic_id) REFERENCES comics(id) ON DELETE CASCADE,
    FOREIGN KEY (keyword_id) REFERENCES keywords(id) ON DELETE CASCADE
);

CREATE INDEX idx_ck_keyword 
ON comic_keywords(keyword_id);

CREATE INDEX idx_ck_keyword_comic 
ON comic_keywords(keyword_id, comic_id);