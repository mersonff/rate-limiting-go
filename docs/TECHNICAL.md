# Documentação Técnica - Rate Limiter

## Visão Geral

Este rate limiter implementa um sistema robusto de limitação de requisições com as seguintes características:

- **Rate Limiting por IP**: Limita requisições baseado no endereço IP do cliente
- **Rate Limiting por Token**: Limita requisições baseado em tokens de acesso
- **Persistência Redis**: Armazenamento distribuído e escalável
- **Strategy Pattern**: Arquitetura flexível para diferentes backends
- **Middleware Gin**: Integração transparente com servidores web

## Arquitetura

### Componentes Principais

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP Client   │───▶│  Gin Middleware │───▶│  Rate Limiter   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                                       │
                                                       ▼
                                              ┌─────────────────┐
                                              │   Redis Store   │
                                              └─────────────────┘
```

### Fluxo de Processamento

1. **Extração de Identificadores**: IP e token são extraídos da requisição
2. **Verificação de Bloqueio**: Verifica se IP/token estão temporariamente bloqueados
3. **Rate Limiting**: Aplica limites baseado em IP e/ou token
4. **Persistência**: Armazena contadores e bloqueios no Redis
5. **Resposta**: Retorna sucesso (200) ou erro (429)

## Implementação Técnica

### Interface RateLimiter

```go
type RateLimiter interface {
    IsAllowed(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
    Block(ctx context.Context, key string, duration time.Duration) error
    IsBlocked(ctx context.Context, key string) (bool, error)
}
```

### Estratégia de Rate Limiting

#### Algoritmo de Janela Deslizante

O rate limiter implementa uma versão simplificada do algoritmo de janela deslizante:

1. **Contador Incremental**: Cada requisição incrementa um contador no Redis
2. **Expiração Automática**: O contador expira automaticamente após a janela de tempo
3. **Verificação de Limite**: Se o contador excede o limite, a requisição é bloqueada
4. **Bloqueio Temporário**: IPs/tokens excedidos são bloqueados por um período configurável

#### Chaves Redis

- **Contadores**: `ip:<IP>` ou `token:<TOKEN>`
- **Bloqueios**: `blocked_ip:<IP>` ou `blocked_token:<TOKEN>`

### Extração de IP

O sistema suporta múltiplas formas de identificar o IP do cliente:

1. **X-Forwarded-For**: Para proxies reversos
2. **X-Real-IP**: Para proxies que definem IP real
3. **RemoteAddr**: Fallback para conexões diretas

### Extração de Token

Tokens são extraídos do header `API_KEY` com suporte a:
- Token simples: `API_KEY: your-token`
- Bearer token: `API_KEY: Bearer your-token`

## Configuração

### Variáveis de Ambiente

| Variável | Descrição | Padrão |
|----------|-----------|--------|
| `REDIS_HOST` | Host do Redis | `localhost` |
| `REDIS_PORT` | Porta do Redis | `6379` |
| `REDIS_PASSWORD` | Senha do Redis | `` |
| `REDIS_DB` | Database do Redis | `0` |
| `RATE_LIMIT_IP_REQUESTS_PER_SECOND` | Limite por IP | `10` |
| `RATE_LIMIT_IP_BLOCK_DURATION_SECONDS` | Duração do bloqueio IP | `300` |
| `RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND` | Limite por token | `100` |
| `RATE_LIMIT_TOKEN_BLOCK_DURATION_SECONDS` | Duração do bloqueio token | `300` |
| `SERVER_PORT` | Porta do servidor | `8080` |

### Configurações Recomendadas

#### Desenvolvimento
```env
RATE_LIMIT_IP_REQUESTS_PER_SECOND=20
RATE_LIMIT_IP_BLOCK_DURATION_SECONDS=60
RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND=200
RATE_LIMIT_TOKEN_BLOCK_DURATION_SECONDS=60
```

#### Produção
```env
RATE_LIMIT_IP_REQUESTS_PER_SECOND=5
RATE_LIMIT_IP_BLOCK_DURATION_SECONDS=600
RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND=50
RATE_LIMIT_TOKEN_BLOCK_DURATION_SECONDS=600
```

## Performance e Escalabilidade

### Otimizações Implementadas

1. **Pipeline Redis**: Operações atômicas para melhor performance
2. **Expiração Automática**: Evita limpeza manual de dados
3. **Connection Pooling**: Reutilização de conexões Redis
4. **Context Timeout**: Prevenção de operações travadas

### Métricas de Performance

- **Latência**: < 1ms por verificação de rate limiting
- **Throughput**: Suporta milhares de requisições por segundo
- **Memória Redis**: ~1KB por IP/token ativo
- **CPU**: Uso mínimo, principalmente I/O

### Considerações de Escalabilidade

1. **Redis Cluster**: Para alta disponibilidade
2. **Load Balancing**: Distribuição de carga
3. **Monitoring**: Métricas e alertas
4. **Circuit Breaker**: Proteção contra falhas do Redis

## Segurança

### Proteções Implementadas

1. **Validação de Input**: Sanitização de IPs e tokens
2. **Rate Limiting**: Prevenção de ataques DDoS
3. **Timeouts**: Prevenção de ataques de negação de serviço
4. **Logging**: Auditoria de tentativas de bypass

### Boas Práticas

1. **HTTPS**: Sempre use em produção
2. **Firewall**: Configure adequadamente
3. **Monitoring**: Monitore tentativas de bypass
4. **Rotação de Tokens**: Implemente expiração de tokens

## Monitoramento

### Métricas Importantes

1. **Rate Limiting Hits**: Número de requisições bloqueadas
2. **Redis Performance**: Latência e throughput
3. **Memory Usage**: Uso de memória do Redis
4. **Error Rates**: Taxa de erros do sistema

### Logs Estruturados

```json
{
  "level": "info",
  "message": "Rate limit exceeded",
  "ip": "192.168.1.100",
  "token": "user-token-123",
  "limit": 10,
  "window": "1s",
  "timestamp": "2024-01-01T12:00:00Z"
}
```

## Troubleshooting

### Problemas Comuns

1. **Redis Connection Failed**
   - Verifique se o Redis está rodando
   - Confirme configurações de host/porta
   - Verifique firewall

2. **Rate Limiting Não Funciona**
   - Verifique configurações de limite
   - Confirme se o middleware está ativo
   - Verifique logs de erro

3. **Performance Degradada**
   - Monitore uso de memória do Redis
   - Verifique número de conexões
   - Considere Redis Cluster

### Comandos de Debug

```bash
# Verificar conectividade Redis
redis-cli ping

# Verificar chaves de rate limiting
redis-cli keys "*ip:*"
redis-cli keys "*token:*"

# Verificar bloqueios
redis-cli keys "*blocked*"

# Monitorar comandos Redis
redis-cli monitor
```

## Extensibilidade

### Adicionando Novos Backends

Para adicionar um novo backend (ex: PostgreSQL, MongoDB):

1. Implemente a interface `RateLimiter`
2. Adicione factory function
3. Atualize configuração
4. Adicione testes

### Exemplo: PostgreSQL Backend

```go
type PostgresStore struct {
    db *sql.DB
}

func (ps *PostgresStore) IsAllowed(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
    // Implementação específica do PostgreSQL
}

func (ps *PostgresStore) Block(ctx context.Context, key string, duration time.Duration) error {
    // Implementação específica do PostgreSQL
}

func (ps *PostgresStore) IsBlocked(ctx context.Context, key string) (bool, error) {
    // Implementação específica do PostgreSQL
}
```

## Roadmap

### Melhorias Futuras

1. **Algoritmos Avançados**: Token bucket, leaky bucket
2. **Métricas Detalhadas**: Prometheus integration
3. **Configuração Dinâmica**: Hot reload de configurações
4. **Multi-tenancy**: Suporte a múltiplos tenants
5. **Machine Learning**: Rate limiting adaptativo

### Contribuições

Contribuições são bem-vindas! Por favor:

1. Fork o projeto
2. Crie uma branch para sua feature
3. Adicione testes
4. Documente mudanças
5. Abra um Pull Request 