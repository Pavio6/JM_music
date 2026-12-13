-- +goose Up
ALTER TABLE accounts ADD alias VARCHAR(60) NOT NULL DEFAULT '', ADD bio VARCHAR(240) NOT NULL DEFAULT '', ADD discoverable BOOLEAN NOT NULL DEFAULT FALSE, ADD inbox BOOLEAN NOT NULL DEFAULT FALSE;
CREATE TABLE follows (
 actor CHAR(32) NOT NULL, target CHAR(32) NOT NULL, PRIMARY KEY(actor,target),
 FOREIGN KEY(actor) REFERENCES accounts(id), FOREIGN KEY(target) REFERENCES accounts(id)
);
CREATE TABLE feedback (
 id CHAR(32) PRIMARY KEY, owner_id CHAR(32) NOT NULL, body VARCHAR(1000) NOT NULL, reply VARCHAR(1000) NOT NULL DEFAULT '',
 created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6), INDEX(owner_id,created_at), FOREIGN KEY(owner_id) REFERENCES accounts(id)
);
CREATE TABLE comments (
 seq BIGINT PRIMARY KEY AUTO_INCREMENT, id CHAR(32) UNIQUE NOT NULL, author CHAR(32) NOT NULL, song_id CHAR(32) NOT NULL,
 parent CHAR(32), body VARCHAR(1000) NOT NULL, hidden BOOLEAN NOT NULL DEFAULT FALSE, INDEX(song_id,seq),
 FOREIGN KEY(author) REFERENCES accounts(id), FOREIGN KEY(song_id) REFERENCES songs(id), FOREIGN KEY(parent) REFERENCES comments(id)
);
CREATE TABLE comment_likes (
 actor CHAR(32) NOT NULL, comment_id CHAR(32) NOT NULL, PRIMARY KEY(actor,comment_id),
 FOREIGN KEY(actor) REFERENCES accounts(id), FOREIGN KEY(comment_id) REFERENCES comments(id)
);
CREATE TABLE messages (
 seq BIGINT PRIMARY KEY AUTO_INCREMENT, id CHAR(32) UNIQUE NOT NULL, sender CHAR(32) NOT NULL, recipient CHAR(32) NOT NULL,
 body VARCHAR(1000) NOT NULL, recalled BOOLEAN NOT NULL DEFAULT FALSE, seen BOOLEAN NOT NULL DEFAULT FALSE,
 sender_deleted BOOLEAN NOT NULL DEFAULT FALSE, recipient_deleted BOOLEAN NOT NULL DEFAULT FALSE,
 sent_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6), INDEX(sender,recipient,seq), INDEX(recipient,sender,seq),
 FOREIGN KEY(sender) REFERENCES accounts(id), FOREIGN KEY(recipient) REFERENCES accounts(id)
);
-- +goose Down
DROP TABLE messages, comment_likes, comments, feedback, follows;
ALTER TABLE accounts DROP COLUMN alias, DROP COLUMN bio, DROP COLUMN discoverable, DROP COLUMN inbox;
