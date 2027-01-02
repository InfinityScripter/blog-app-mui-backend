import pytest

DECISIONS = """
INSERT INTO audit_logs (id, action, metadata, created_at)
VALUES
  ('1', 'bot.relevance_kept', '{"title": "kept"}', NOW()),
  ('2', 'bot.relevance_kept', '{"title": "kept"}', NOW()),
  ('3', 'bot.relevance_shadow_dropped', '{"title": "fashion", "stage": "blocklist"}', NOW()),
  ('4', 'bot.relevance_shadow_dropped', '{"title": "old chip", "stage": "llm", "score": 3, "reason": "not AI"}',
    NOW() - INTERVAL '2 hours'),
  ('5', 'bot.relevance_dropped', '{}', NOW() - INTERVAL '1 hour'),
  ('6', 'bot.relevance_shadow_dropped', '{"title": "phone", "stage": "llm", "score": 2}', NOW() - INTERVAL '1 day'),
  ('7', 'bot.relevance_shadow_dropped', '{"title": "too old", "stage": "llm"}', NOW() - INTERVAL '10 days'),
  ('8', 'post.created', '{"title": "another event"}', NOW())
"""


@pytest.mark.pgsql('blog_app', queries=[DECISIONS])
async def test_summary(run_command):
    output = await run_command('relevance-summary', '--days', '7', '--limit', '3')

    assert output == """
=== Relevance decisions — last 7 days ===
total decisions emitted : 6
  kept (LLM/fail-open)  : 2  (33%)
  WOULD-drop (shadow)   : 3  (50%)
  actually dropped (on) : 1  (17%)

--- would-drop by stage ---
  llm        2
  ?          1
  blocklist  1

--- would-drop sample (≤3, LLM-stage first — check for false drops) ---
  [llm       score=3] old chip
      ↳ not AI
  [llm       score=2] phone
  [blocklist score=-] fashion

Next: if the would-drop list looks right (no good AI/tech stories), set
RELEVANCE_MODE=on in the bot .env.production and restart blog-newsbot.

"""


async def test_summary_without_decisions(run_command):
    assert await run_command('relevance-summary') == """
=== Relevance decisions — last 14 days ===
No bot.relevance_* audit rows yet. The bot logs decisions on each cron run
(default 09:00 Europe/Moscow). Wait for a run or trigger /fetch, then re-run.

"""
