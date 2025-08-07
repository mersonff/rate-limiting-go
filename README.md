# Rate Limiter em Go

Um rate limiter robusto em Go que pode ser configurado para limitar o número máximo de requisições por segundo com base em um endereço IP específico ou em um token de acesso.

## Características

- **Rate Limiting por IP**: Restringe o número de requisições por endereço IP
- **Rate Limiting por Token**: Restringe o número de requisições por token de acesso
- **Configuração Flexível**: Configuração via variáveis de ambiente ou arquivo `.env`
- **Persistência Redis**: Armazenamento de dados no Redis com strategy pattern
- **Middleware Gin**: Integração fácil como middleware para servidores web
- **Docker Support**: Containerização completa com docker-compose
- **Testes Automatizados**: Testes unitários e de integração

## Arquitetura

```
rate-limiting/
├── cmd/server/          # Aplicação principal
├── internal/
│   ├── config/         # Configuração e variáveis de ambiente
│   ├── limiter/        # Lógica do rate limiter
│   └── middleware/     # Middleware para Gin
├── scripts/            # Scripts de teste
├── docker-compose.yml  # Orquestração de containers
└── Dockerfile         # Container da aplicação
```

## Configuração

### Variáveis de Ambiente

Crie um arquivo `.env` na raiz do projeto ou configure as seguintes variáveis:

```env
# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Rate Limiter Configuration
RATE_LIMIT_IP_REQUESTS_PER_SECOND=10
RATE_LIMIT_IP_BLOCK_DURATION_SECONDS=300
RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND=100
RATE_LIMIT_TOKEN_BLOCK_DURATION_SECONDS=300

# Server Configuration
SERVER_PORT=8080
```

### Configurações de Rate Limiting

- **IP Requests Per Second**: Número máximo de requisições por segundo por IP
- **IP Block Duration**: Tempo de bloqueio em segundos quando o limite é excedido
- **Token Requests Per Second**: Número máximo de requisições por segundo por token
- **Token Block Duration**: Tempo de bloqueio em segundos quando o limite é excedido

## Uso

### Executando com Docker Compose

1. Clone o repositório:
```bash
git clone <repository-url>
cd rate-limiting
```

2. Execute com docker-compose:
```bash
docker-compose up --build
```

3. Teste a aplicação:
```bash
# Health check
curl http://localhost:8080/health

# Teste básico
curl http://localhost:8080/

# Teste com token
curl -H "API_KEY: your-token" http://localhost:8080/api/test
```

### Executando Localmente

1. Instale as dependências:
```bash
go mod download
```

2. Configure o Redis (ou use Docker):
```bash
docker run -d -p 6379:6379 redis:7-alpine
```

3. Execute a aplicação:
```bash
go run cmd/server/main.go
```

## API Endpoints

### GET /health
Endpoint de health check da aplicação.

**Response:**
```json
{
  "status": "healthy",
  "timestamp": 1640995200
}
```

### GET /
Endpoint principal da aplicação.

**Response:**
```json
{
  "message": "Rate limiter is working!",
  "timestamp": 1640995200
}
```

### POST /api/test
Endpoint de teste para demonstrar o rate limiting.

**Headers:**
- `API_KEY`: Token de acesso (opcional)

**Response:**
```json
{
  "message": "API endpoint reached successfully",
  "timestamp": 1640995200
}
```

## Rate Limiting

### Por IP
- Limite padrão: 10 requisições por segundo
- Quando excedido: IP bloqueado por 5 minutos (300 segundos)
- Identificação: Baseada em `X-Forwarded-For`, `X-Real-IP` ou `RemoteAddr`

### Por Token
- Limite padrão: 100 requisições por segundo
- Quando excedido: Token bloqueado por 5 minutos (300 segundos)
- Header: `API_KEY: <token>` ou `API_KEY: Bearer <token>`
- **Prioridade**: Token tem precedência sobre IP

### Resposta de Erro
Quando o limite é excedido, a API retorna:

**Status:** `429 Too Many Requests`

**Response:**
```json
{
  "error": "you have reached the maximum number of requests or actions allowed within a certain time frame"
}
```

## Testes

### Executando Testes Unitários
```bash
go test ./internal/limiter/...
```

### Executando Testes de Integração
```bash
# Inicie os serviços
docker-compose up -d

# Execute o script de teste
chmod +x scripts/test_rate_limiter.sh
./scripts/test_rate_limiter.sh
```

### Testes Manuais

1. **Teste de Rate Limiting por IP:**
```bash
# Faça 12 requisições rapidamente (limite é 10/s)
for i in {1..12}; do
  curl -s -w "%{http_code}\n" http://localhost:8080/api/test
  sleep 0.1
done
```

2. **Teste de Rate Limiting por Token:**
```bash
# Faça requisições com token
for i in {1..5}; do
  curl -s -w "%{http_code}\n" -H "API_KEY: test-token" http://localhost:8080/api/test
  sleep 0.1
done
```

## Estrutura do Código

### Strategy Pattern
O rate limiter usa o pattern Strategy para permitir diferentes backends de armazenamento:

```go
type RateLimiter interface {
    IsAllowed(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
    Block(ctx context.Context, key string, duration time.Duration) error
    IsBlocked(ctx context.Context, key string) (bool, error)
}
```

### Implementações Disponíveis
- **RedisStore**: Implementação usando Redis (recomendado para produção)
- **MockStore**: Implementação para testes

### Middleware
O middleware para Gin é facilmente integrável:

```go
router := gin.Default()
router.Use(middleware.RateLimiterMiddleware(rateLimiter))
```

## Monitoramento

### Logs
A aplicação registra logs detalhados sobre:
- Inicialização do servidor
- Conexão com Redis
- Erros de rate limiting
- Shutdown graceful

### Métricas Redis
Você pode monitorar o Redis para ver:
- Chaves de rate limiting ativas
- Contadores de requisições
- Bloqueios temporários

## Produção

### Considerações de Performance
- Use Redis Cluster para alta disponibilidade
- Configure connection pooling adequado
- Monitore o uso de memória do Redis
- Implemente circuit breakers para falhas do Redis

### Segurança
- Use HTTPS em produção
- Configure firewalls adequadamente
- Monitore tentativas de bypass do rate limiting
- Implemente logging de auditoria

## Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes. 