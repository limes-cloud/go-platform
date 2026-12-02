SET NAMES utf8mb4;

INSERT INTO `gw_route`
  (`name`, `description`, `enabled`, `priority`, `match_expression`, `rewrites`, `upstream`, `response`, `middlewares`, `metadata`)
SELECT
  '短链公共入口',
  'dzurl.com/{code} 内部重写到 shortlink 公共解析路由',
  1, 1050,
  'req_method_in("GET", "HEAD") && req_host_in("dzurl.com", "www.dzurl.com") && req_path_regex("^/[A-Za-z0-9_-]{1,64}$")',
  JSON_ARRAY(JSON_OBJECT(
    'name', '短码路径重写',
    'priority', 100,
    'match', JSON_OBJECT(
      'expression', 'req_method_in("GET", "HEAD")',
      'terminal', TRUE
    ),
    'actions', JSON_ARRAY(JSON_OBJECT(
      'type', 'PATH_REGEX_REPLACE',
      'params', JSON_OBJECT(
        'pattern', '^/([A-Za-z0-9_-]{1,64})$',
        'replacement', '/shortlink/open/$1'
      )
    ))
  )),
  '{"protocol":"HTTP","timeoutMs":10000,"backends":[{"target":"127.0.0.1:7208"}]}',
  '{"format":false,"headers":{}}',
  NULL,
  NULL
WHERE NOT EXISTS (SELECT 1 FROM `gw_route` WHERE `name` = '短链公共入口');

INSERT INTO `gw_route`
  (`name`, `description`, `enabled`, `priority`, `match_expression`, `rewrites`, `upstream`, `response`, `middlewares`, `metadata`)
SELECT
  '短链服务公共路由',
  '直接访问 /shortlink/open/* 的公共解析入口',
  1, 100,
  'req_method_in("GET", "HEAD") && (req_path_prefix_in("/shortlink/open/", false) || req_path_in("/shortlink/open"))',
  JSON_ARRAY(),
  '{"protocol":"HTTP","timeoutMs":10000,"backends":[{"target":"127.0.0.1:7208"}]}',
  '{"format":false,"headers":{}}',
  NULL,
  NULL
WHERE NOT EXISTS (SELECT 1 FROM `gw_route` WHERE `name` = '短链服务公共路由');

INSERT INTO `gw_route`
  (`name`, `description`, `enabled`, `priority`, `match_expression`, `rewrites`, `upstream`, `response`, `middlewares`, `metadata`)
SELECT
  '短链管理 API',
  'shortlink 管理 API',
  1, 100,
  'req_path_prefix_in("/shortlink/admin/", false) || req_path_in("/shortlink/admin")',
  JSON_ARRAY(),
  '{"protocol":"HTTP","timeoutMs":10000,"backends":[{"target":"127.0.0.1:7208"}]}',
  '{"format":true,"headers":{}}',
  '[{"name":"auth","options":{"url":"http://127.0.0.1:7202/manager/api/v1/authorize/token/parse","method":"POST","contentType":"application/json;charset=utf8","whitelist":[{"path":"/*","method":"OPTIONS"}]}}]',
  NULL
WHERE NOT EXISTS (SELECT 1 FROM `gw_route` WHERE `name` = '短链管理 API');
