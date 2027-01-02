
      CREATE TABLE IF NOT EXISTS llm_timeline_models (
        id TEXT PRIMARY KEY,
        slug TEXT NOT NULL,
        vendor TEXT NOT NULL,
        name TEXT NOT NULL,
        release_date TEXT NOT NULL,
        context_tokens INTEGER,
        params TEXT,
        highlight TEXT NOT NULL,
        description TEXT NOT NULL,
        capabilities JSONB NOT NULL DEFAULT '[]'::jsonb,
        source_url TEXT NOT NULL,
        wiki_url TEXT,
        fun_fact TEXT,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
      );
      CREATE UNIQUE INDEX IF NOT EXISTS llm_timeline_models_slug_unique ON llm_timeline_models (slug);
      CREATE INDEX IF NOT EXISTS llm_timeline_models_release_date_idx ON llm_timeline_models (release_date);
    