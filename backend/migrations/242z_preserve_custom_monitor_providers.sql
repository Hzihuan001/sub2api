-- Expand the monitor provider CHECKs before upstream 243. Its Ollama guard
-- then skips a narrower CHECK that would reject existing Kiro or Cursor rows.

ALTER TABLE channel_monitors
    DROP CONSTRAINT IF EXISTS channel_monitors_provider_check,
    ADD CONSTRAINT channel_monitors_provider_check
        CHECK (provider IN ('openai', 'anthropic', 'gemini', 'grok', 'antigravity',
                            'kimi', 'zhipu', 'deepseek', 'minimax', 'opencode_go',
                            'kiro', 'cursor', 'ollama_cloud'));

ALTER TABLE channel_monitor_request_templates
    DROP CONSTRAINT IF EXISTS channel_monitor_request_templates_provider_check,
    ADD CONSTRAINT channel_monitor_request_templates_provider_check
        CHECK (provider IN ('openai', 'anthropic', 'gemini', 'grok', 'antigravity',
                            'kimi', 'zhipu', 'deepseek', 'minimax', 'opencode_go',
                            'kiro', 'cursor', 'ollama_cloud'));
