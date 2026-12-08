-- Reconcile the schema after historical custom migration 245 restores
-- platform CHECKs and the monitor provider list from before Ollama Cloud.
-- Quota and composite platforms use the application platform catalog.

ALTER TABLE user_platform_quotas
    DROP CONSTRAINT IF EXISTS user_platform_quotas_platform_check;

ALTER TABLE composite_model_routes
    DROP CONSTRAINT IF EXISTS composite_model_routes_target_platform_check;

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
