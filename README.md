# module-observability

Módulo reutilizável de observabilidade (Gin):
- Request ID (X-Request-ID)
- Middleware de log request/response
- Sanitização de dados sensíveis
- Limite de tamanho de body

## Uso (Gin)

    r := gin.New()

    cfg := config.Default()
    log := logger.Std()

    r.Use(ginobs.Middleware(cfg, log))
