-- Удаляет повторные окна записи teacher.dog: несколько строк с одним и тем же временем начала.
--
-- Нужен, только если сервис при старте пишет в журнал «A best-effort migration failed» про
-- 0005_dogs_booking_slots_starts_at_unique. Пока повторы есть, база не может запретить новые.
--
-- Из каждой группы остаётся окно с действующей заявкой, а если заявок нет, то самое старое. Вместе с лишними окнами
-- удаляются их отклонённые и отменённые заявки. Если на одно время действуют две заявки, файл покажет их и ничего
-- не удалит: кого из клиентов перенести, решаешь ты.
--
-- 1. Сделай копию базы:
--      sudo -u postgres pg_dump dogs_teacher > dogs_teacher.sql
-- 2. Запусти этот файл:
--      sudo -u postgres psql dogs_teacher < delete-duplicate-slots.sql
-- 3. Перезапусти сервис, индекс он создаст сам:
--      systemctl restart blog-backend

\set ON_ERROR_STOP on

WITH active AS (
    SELECT
        slots.starts_at,
        clients.name,
        clients.phone,
        requests.status,
        COUNT(*) OVER (PARTITION BY slots.starts_at) AS total
    FROM dogs_booking_requests AS requests
    JOIN dogs_booking_slots AS slots ON slots.id = requests.slot_id
    JOIN dogs_clients AS clients ON clients.id = requests.client_id
    WHERE requests.status IN ('pending', 'confirmed')
)
SELECT starts_at, name, phone, status FROM active WHERE total > 1 ORDER BY starts_at;

SELECT :ROW_COUNT > 0 AS has_conflicts \gset

\if :has_conflicts
    \echo 'Это действующие заявки на одно и то же время. Отмени лишнюю в админке teacher.dog и запусти файл снова.'
    \echo 'Ничего не удалено.'
    \quit
\endif

WITH ranked AS (
    SELECT
        slots.id,
        ROW_NUMBER() OVER (
            PARTITION BY slots.starts_at
            ORDER BY
                EXISTS (
                    SELECT 1 FROM dogs_booking_requests AS requests
                    WHERE requests.slot_id = slots.id AND requests.status IN ('pending', 'confirmed')
                ) DESC,
                slots.created_at
        ) AS place
    FROM dogs_booking_slots AS slots
)
DELETE FROM dogs_booking_slots
WHERE id IN (SELECT id FROM ranked WHERE place > 1);
