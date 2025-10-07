
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    session_id VARCHAR(255) NOT NULL UNIQUE, 
    avatar_id INT NOT NULL,
    avatar_url VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    created_at TIMESTAMP NOT NULL,
    expires_at TIMESTAMP NOT NULL
);

CREATE TABLE post (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    image_url TEXT,
    user_session_id VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    archived_at TIMESTAMP,
    is_archived BOOLEAN NOT NULL DEFAULT FALSE,
    FOREIGN KEY (user_session_id) REFERENCES users(session_id)
);

CREATE TABLE comment (
    id SERIAL PRIMARY KEY,
    post_id INT NOT NULL,
    parent_comment_id INT, 
    user_session_id VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    image_url TEXT,
    created_at TIMESTAMP NOT NULL,
    display_name VARCHAR(255) NOT NULL,
    avatar_url VARCHAR(255) NOT NULL,
    FOREIGN KEY (post_id) REFERENCES post(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_comment_id) REFERENCES comment(id) ON DELETE CASCADE,
    FOREIGN KEY (user_session_id) REFERENCES users(session_id)
);