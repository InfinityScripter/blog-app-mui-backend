INSERT INTO posts (id, publish, title, description, content, cover_url, cover_credit_name, cover_credit_url, tags,
                   meta_title, meta_description, meta_keywords, favorite_person, user_id, author)
VALUES (@id, @publish, @title, @description, @content, @cover_url, @cover_credit_name, @cover_credit_url, @tags,
        @meta_title, @meta_description, @meta_keywords, @favorite_person, @user_id, @author)
RETURNING id, publish, title, description, content, cover_url, cover_credit_name, cover_credit_url, tags, meta_title,
          meta_description, meta_keywords, total_views, total_shares, total_comments, total_favorites, favorite_person,
          comments, user_id, author, created_at, updated_at
