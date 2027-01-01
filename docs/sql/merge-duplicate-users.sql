-- Объединяет две учётные записи, адреса которых отличаются только регистром букв: Ann@example.com и ann@example.com.
--
-- Нужен, только если сервис при старте пишет в журнал «A best-effort migration failed» про 0002_users_email_lower_unique.
-- Пока в таблице есть такие пары, база не может запретить новые.
--
-- 1. Сделай копию базы:
--      sudo -u postgres pg_dump blog_app > blog_app.sql
-- 2. Найди пары. Оставляй ту запись, с которой человек входит: с паролем, подтверждённым адресом, более старую.
--      sudo -u postgres psql blog_app -c "
--        SELECT id, email, role, password_hash IS NOT NULL AS has_password, is_email_verified, created_at FROM users
--        WHERE LOWER(email) IN (SELECT LOWER(email) FROM users GROUP BY LOWER(email) HAVING COUNT(*) > 1)
--        ORDER BY LOWER(email), created_at"
-- 3. Запусти этот файл для каждой пары, подставив id:
--      sudo -u postgres psql blog_app -v keep=ОСТАВИТЬ -v drop=УДАЛИТЬ < merge-duplicate-users.sql
-- 4. Перезапусти сервис, индекс он создаст сам:
--      systemctl restart blog-backend

\set ON_ERROR_STOP on

-- С ошибкой в id пропала бы чужая запись вместе с постами.
SELECT COUNT(*) = 2 AND COUNT(DISTINCT LOWER(email)) = 1 AS is_pair FROM users WHERE id IN (:'keep', :'drop') \gset

\if :is_pair
\else
    \echo 'Это не две записи с одним адресом. Проверь id. Ничего не изменено.'
    \quit
\endif

BEGIN;

UPDATE posts SET user_id = :'keep' WHERE user_id = :'drop';
UPDATE files SET user_id = :'keep' WHERE user_id = :'drop';
UPDATE audit_logs SET actor_id = :'keep' WHERE actor_id = :'drop';

-- Комментарии лежат внутри поста, автор указан в них по id.
UPDATE posts SET comments = REPLACE(comments::TEXT, :'drop', :'keep')::JSONB WHERE POSITION(:'drop' IN comments::TEXT) > 0;

-- Сессии второй записи удалятся вместе с ней: человеку придётся войти ещё раз.
DELETE FROM users WHERE id = :'drop';

UPDATE users SET email = LOWER(email) WHERE id = :'keep';

COMMIT;
