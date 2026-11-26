# Melhorias Futuras

Backlog de melhorias identificadas durante o desenvolvimento inicial.

---

## Alta Prioridade

- **Retry com backoff exponencial**: atualmente, se o endpoint externo estiver indisponível, a coleta é descartada. Implementar fila de retry com backoff (ex: 1s → 2s → 4s → 8s, máximo 3 tentativas).

- **Persistência local em caso de falha**: acumular payloads em um arquivo local (NDJSON) quando o endpoint não estiver acessível, e reenviar ao reconectar.

## Métricas Adicionais

- **Rede por container**: bytes enviados/recebidos por container individual (disponível na Docker Stats API).
- **I/O de disco por container**: leituras e escritas em bytes/s por container.
- **Processos do host**: top-N processos por consumo de CPU e memória.
- **Load average**: carga média do sistema (1m, 5m, 15m).
- **Temperatura da CPU**: via sensors (onde disponível).

## Operacional

- **Modo verbose/debug**: flag `--debug` ou variável `MONITOR_DEBUG=true` para logar o payload completo a cada coleta.
- **Compressão gzip**: enviar o payload comprimido com `Content-Encoding: gzip` para reduzir banda.
- **Múltiplas VPSs no mesmo endpoint**: já suportado via `instance_id`, mas documentar o contrato de API esperado pelo receptor.
- **Healthcheck endpoint com metadados**: `/health` poderia retornar versão do binário, uptime do daemon, e timestamp da última coleta bem-sucedida.

## Segurança

- **TLS mútuo (mTLS)**: para ambientes de alta segurança, suportar certificado cliente no envio HTTP.
- **Rate limiting no trigger**: limitar chamadas ao `/trigger` para evitar abuso (ex: máximo 1 coleta por minuto via trigger).

## Distribuição

- **Dockerfile**: imagem Alpine mínima para rodar o monitor como container no próprio EasyPanel.
- **Script de instalação**: shell script que baixa o binário pré-compilado, cria o `.env`, e configura o systemd automaticamente.
- **GitHub Releases**: pipeline CI para compilar e publicar binários Linux (amd64, arm64) a cada tag.
