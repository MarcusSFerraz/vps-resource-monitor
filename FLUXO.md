# Fluxo do Sistema — VPS Resource Monitor

## Visão Geral

Daemon em Go que roda na VPS, coleta métricas do sistema host e de todos os containers Docker, e envia via HTTP POST para um endpoint externo. Suporta coleta agendada e coleta forçada sob demanda.

---

## Fluxo de Coleta Agendada

```
[VPS Monitor Daemon]
        │
        ├─ na inicialização: coleta imediata
        │
        └─ ticker a cada MONITOR_INTERVAL (padrão: 30 min)
                │
                ├── collector/system.go  →  CPU, RAM, Disco, Rede, Uptime
                │
                └── collector/docker.go  →  todos os containers (ativos e inativos)
                                             CPU%, RAM usada/limite, uptime por container
                        │
                        ▼
              sender/http.go  →  POST MONITOR_ENDPOINT
                                 Authorization: Bearer MONITOR_TOKEN
                                 Content-Type: application/json
                                 Body: payload JSON (ver seção Payload)
```

---

## Fluxo de Force Trigger (coleta imediata)

```
[App Mobile]
      │  usuário abre a tela ou pressiona "atualizar"
      ▼
[Endpoint Externo]
      │  recebe a solicitação de refresh do mobile
      ▼
POST http://<ip-da-vps>:<MONITOR_TRIGGER_PORT>/trigger
     Authorization: Bearer MONITOR_TOKEN
      │
      ▼
[VPS Monitor — trigger/server.go]
      │  valida token, dispara coleta em goroutine
      │  responde imediatamente: {"status": "collecting"}
      ▼
[collector + sender]  →  POST MONITOR_ENDPOINT com dados frescos
```

---

## Fluxo de Leitura no Mobile

```
App em background   →  nenhuma ação (endpoint externo serve dado em cache)
App em focus        →  polling GET no Endpoint Externo a cada 1 min (lê cache)
App force refresh   →  POST /trigger no Monitor → dados frescos → cache atualizado
```

A VPS não recebe carga do mobile diretamente em modo normal. Apenas o trigger HTTP e o envio agendado partem da VPS para o endpoint externo.

---

## Variáveis de Ambiente

| Variável             | Obrigatória | Padrão | Descrição                                              |
|----------------------|:-----------:|--------|--------------------------------------------------------|
| MONITOR_ENDPOINT     | Sim         | —      | URL destino dos dados (POST JSON)                      |
| MONITOR_TOKEN        | Sim         | —      | Bearer token de autenticação                           |
| MONITOR_INSTANCE_ID  | Sim         | —      | UUID fixo que identifica esta VPS                      |
| MONITOR_INTERVAL     | Não         | `30m`  | Intervalo de coleta. Exemplos: `5m`, `1h`, `30m`      |
| MONITOR_TRIGGER_PORT | Não         | `9191` | Porta do servidor de trigger. `0` para desativar       |

---

## Endpoint de Trigger HTTP

```
POST http://<ip>:<MONITOR_TRIGGER_PORT>/trigger
Authorization: Bearer <MONITOR_TOKEN>

200 OK  →  {"status": "collecting"}
401     →  {"error": "unauthorized"}
405     →  method not allowed (apenas POST aceito)

GET http://<ip>:<MONITOR_TRIGGER_PORT>/health
200 OK  →  {"status": "ok"}
```

---

## Payload JSON Enviado

```json
{
  "id_instancia": "uuid-fixo-desta-vps",
  "coletado_em": "2026-11-26T14:30:00Z",
  "sistema": {
    "hostname": "minha-vps",
    "tempo_ativo_segundos": 86400,
    "cpu": {
      "nucleos": 4,
      "uso_percentual": 23.5
    },
    "memoria": {
      "total_mb": 8192.0,
      "usado_mb": 4096.0,
      "disponivel_mb": 4096.0,
      "uso_percentual": 50.0
    },
    "disco": [
      {
        "caminho": "/",
        "total_gb": 100.0,
        "usado_gb": 45.0,
        "livre_gb": 55.0,
        "uso_percentual": 45.0
      }
    ],
    "rede": {
      "bytes_enviados": 1234567,
      "bytes_recebidos": 9876543
    }
  },
  "containers": [
    {
      "id": "abc123def456",
      "nome": "meu-app",
      "imagem": "nginx:latest",
      "status": "running",
      "cpu_percentual": 2.3,
      "memoria_usado_mb": 128.0,
      "memoria_limite_mb": 512.0,
      "memoria_percentual": 25.0,
      "tempo_ativo_segundos": 86400
    },
    {
      "id": "def789ghi012",
      "nome": "app-parado",
      "imagem": "redis:7",
      "status": "exited",
      "cpu_percentual": 0,
      "memoria_usado_mb": 0,
      "memoria_limite_mb": 0,
      "memoria_percentual": 0,
      "tempo_ativo_segundos": 0
    }
  ]
}
```

Containers parados (`status != "running"`) aparecem no payload com métricas zeradas — apenas `id`, `nome`, `imagem` e `status` são preenchidos.

---

## Build e Deploy

### Pré-requisitos na VPS

```bash
# Instalar Go (se não tiver)
wget https://go.dev/dl/go1.22.linux-amd64.tar.gz
tar -C /usr/local -xzf go1.22.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### Build na VPS

```bash
git clone <repo> /opt/vps-monitor
cd /opt/vps-monitor
go mod tidy
go build -o vps-monitor .
```

### Variáveis de ambiente

```bash
cp .env.example /etc/vps-monitor.env
# edite o arquivo com seus valores reais
nano /etc/vps-monitor.env
```

### Rodar como serviço systemd

```bash
cp vps-monitor.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable vps-monitor
systemctl start vps-monitor
systemctl status vps-monitor
```

### Logs

```bash
journalctl -u vps-monitor -f
```

### Testar trigger manualmente

```bash
curl -X POST http://localhost:9191/trigger \
  -H "Authorization: Bearer seu-token-aqui"
# resposta: {"status":"collecting"}
```

---

## EasyPanel — Configuração de Porta

Para o trigger externo funcionar, exponha a porta do monitor no EasyPanel:

1. Abra o serviço do monitor no EasyPanel
2. Em **Ports**, adicione: `9191:9191` (ou a porta definida em `MONITOR_TRIGGER_PORT`)
3. Certifique-se de que o firewall da VPS permite a porta configurada (ou use um domínio HTTPS pelo EasyPanel)

O Docker socket é montado automaticamente quando o container tem acesso a `/var/run/docker.sock`. Configure no EasyPanel em **Volumes**: `/var/run/docker.sock:/var/run/docker.sock`.
