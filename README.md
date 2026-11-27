# VPS Resource Monitor

Daemon em Go que coleta métricas de recursos da VPS e dos containers Docker, enviando os dados via HTTP POST para um endpoint externo. Desenvolvido para funcionar com VPSs gerenciadas pelo EasyPanel.

---

## O que é coletado

**Sistema (host)**
- CPU: núcleos e uso percentual
- Memória: total, usada, disponível e percentual
- Disco: por ponto de montagem — total, usado, livre e percentual
- Rede: bytes enviados e recebidos (acumulado)
- Hostname e uptime

**Containers Docker** (ativos e inativos)
- Nome, imagem e status
- CPU % em uso
- Memória usada, limite alocado e percentual
- Uptime do container

---

## Instalação na VPS

### 1. Instalar Go

```bash
wget https://go.dev/dl/go1.22.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

### 2. Clonar e compilar

```bash
git clone <url-do-repositorio> /opt/vps-monitor
cd /opt/vps-monitor
go mod tidy
go build -o vps-monitor .
sudo cp vps-monitor /usr/local/bin/vps-monitor
```

### 3. Configurar variáveis de ambiente

```bash
sudo cp .env.example /etc/vps-monitor.env
sudo nano /etc/vps-monitor.env
```

Preencha o arquivo com seus valores:

```env
MONITOR_ENDPOINT=https://seu-endpoint.com/metrics
MONITOR_TOKEN=seu-token-secreto-aqui
MONITOR_INSTANCE_ID=uuid-unico-desta-vps
MONITOR_INTERVAL=30m
MONITOR_TRIGGER_PORT=9191
```

> Para gerar um UUID: `uuidgen` no terminal da VPS.

### 4. Instalar como serviço systemd

```bash
sudo cp vps-monitor.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable vps-monitor
sudo systemctl start vps-monitor
```

Verificar se está rodando:

```bash
sudo systemctl status vps-monitor
```

Ver logs em tempo real:

```bash
sudo journalctl -u vps-monitor -f
```

---

## Configuração — Variáveis de Ambiente

| Variável             | Obrigatória | Padrão | Descrição                                              |
|----------------------|:-----------:|--------|--------------------------------------------------------|
| `MONITOR_ENDPOINT`   | Sim         | —      | URL destino dos dados (HTTP POST JSON)                 |
| `MONITOR_TOKEN`      | Sim         | —      | Bearer token de autenticação                           |
| `MONITOR_INSTANCE_ID`| Sim         | —      | UUID fixo que identifica esta VPS                      |
| `MONITOR_INTERVAL`   | Não         | `30m`  | Intervalo de coleta. Exemplos: `5m`, `1h`, `30s`      |
| `MONITOR_TRIGGER_PORT`| Não        | `9191` | Porta do servidor de trigger. `0` para desativar       |

---

## Configuração no EasyPanel

Se o monitor rodar como container no EasyPanel, configure:

**Volumes** — para acessar os containers Docker:
```
/var/run/docker.sock  →  /var/run/docker.sock
```

**Ports** — para o endpoint de trigger (use a mesma porta configurada em `MONITOR_TRIGGER_PORT`):
```
9191  →  9191
```

**Environment** — adicione as variáveis do `.env.example` na interface do EasyPanel.

---

## Trigger de Coleta Imediata

O monitor expõe um servidor HTTP local para forçar uma coleta sem esperar o intervalo agendado. Útil quando um app mobile solicita dados frescos.

```bash
# Forçar coleta imediata
curl -X POST http://localhost:9191/trigger \
  -H "Authorization: Bearer seu-token-aqui"

# Resposta de sucesso
{"status":"collecting"}

# Verificar se o serviço está no ar
curl http://localhost:9191/health
{"status":"ok"}
```

O token usado no trigger é o mesmo `MONITOR_TOKEN`.

---

## Formato do Payload enviado

```json
{
  "id_instancia": "uuid-desta-vps",
  "coletado_em": "2026-11-26T14:30:00Z",
  "sistema": {
    "hostname": "minha-vps",
    "tempo_ativo_segundos": 86400,
    "cpu": { "nucleos": 4, "uso_percentual": 23.5 },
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
    "rede": { "bytes_enviados": 1234567, "bytes_recebidos": 9876543 }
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

Containers parados aparecem no payload com métricas zeradas — apenas `id`, `name`, `image` e `status` são preenchidos.

---

## Comportamento do daemon

- **Na inicialização**: faz uma coleta imediata antes de aguardar o primeiro intervalo
- **Coleta agendada**: a cada `MONITOR_INTERVAL` (padrão 30 minutos)
- **Coleta concorrente**: se um trigger chegar durante uma coleta em andamento, ele é ignorado (não acumula execuções paralelas)
- **Erros de envio**: logados e descartados; a próxima coleta agendada ocorre normalmente
- **Erros do Docker**: se o socket estiver inacessível, o payload é enviado sem a seção de containers

---

## Estrutura do Projeto

```
├── main.go              Orquestra daemon, scheduler e servidor de trigger
├── config/config.go     Carrega e valida variáveis de ambiente
├── collector/
│   ├── system.go        Coleta métricas do sistema host
│   └── docker.go        Coleta métricas dos containers Docker
├── sender/http.go       Envia payload via HTTP POST
├── trigger/server.go    Servidor HTTP para coleta forçada
├── .env.example         Template de configuração
├── vps-monitor.service  Arquivo de serviço systemd
├── FLUXO.md             Documentação técnica detalhada do fluxo
└── melhorias.md         Backlog de melhorias futuras
```

---

## Dependências

- [gopsutil](https://github.com/shirou/gopsutil) — métricas do sistema
- [Docker SDK for Go](https://github.com/docker/docker) — acesso à API Docker via socket
