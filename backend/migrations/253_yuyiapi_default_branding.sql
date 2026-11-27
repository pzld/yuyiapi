-- Rename the inherited default site name without overwriting custom branding.
UPDATE settings
SET value = 'YuYiAPI', updated_at = NOW()
WHERE key = 'site_name' AND LOWER(BTRIM(value)) = 'sub2api';
