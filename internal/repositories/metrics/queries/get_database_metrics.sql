SELECT
    pg_database_size(current_database()) AS size_bytes,
    (SELECT COUNT(*) FROM pg_stat_activity WHERE datname = current_database()) AS active_connections
