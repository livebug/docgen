# HTTP 备用方案

```bash
docgen serve --port 8787 --token secret
```

- `GET /api/health`
- `GET/POST /api/templates`
- `GET/DELETE /api/templates/{id}`
- `POST /api/schemas/merge`
- `POST /api/renders`
- `GET /api/openapi.json`

鉴权：

```http
Authorization: Bearer secret
```

Web：`http://host:8787/?token=secret`。

完整说明：`docs/api.md`。
