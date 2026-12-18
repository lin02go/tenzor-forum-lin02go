-- 在已选中的练习库或检查库执行。全部为只读查询。
SELECT TABLE_NAME, COLUMN_NAME, REFERENCED_TABLE_NAME
FROM information_schema.KEY_COLUMN_USAGE
WHERE TABLE_SCHEMA = DATABASE() AND REFERENCED_TABLE_NAME IS NOT NULL
ORDER BY TABLE_NAME, COLUMN_NAME;

-- 从现有记录选一组键，观察两个方向的 key、type 和 rows。
SET @pid = (SELECT post_id FROM post_boards ORDER BY id DESC LIMIT 1);
SET @bid = (SELECT board_id FROM post_boards ORDER BY id DESC LIMIT 1);
EXPLAIN SELECT board_id FROM post_boards WHERE post_id=@pid AND deleted_at IS NULL;
EXPLAIN SELECT post_id FROM post_boards WHERE board_id=@bid AND deleted_at IS NULL;

-- 两个查询都应返回 0。
SELECT COUNT(*) AS orphan_comments FROM comments c
LEFT JOIN posts p ON p.id=c.post_id AND p.deleted_at IS NULL
WHERE c.deleted_at IS NULL AND p.id IS NULL;

SELECT COUNT(*) AS double_use FROM users u JOIN resource r ON r.id=u.avatar_id
WHERE u.deleted_at IS NULL AND r.post_id IS NOT NULL;
