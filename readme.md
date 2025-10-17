# 📚 Worker Pool Modular em Go
Cansado de sistemas que travam sob carga? Este projeto é um Worker Pool de alto desempenho construído no coração da concorrência de Go. Ele transforma o processamento lento e sequencial de tarefas (como criação de perfis e envio de e-mails) em um sistema assíncrono, escalável e resiliente. Com uma API HTTP modular, ele não apenas aceita milhares de tarefas sem bloquear, mas também se protege contra sobrecarga e fornece feedback detalhado sobre cada job processado. É a solução perfeita para desacoplar e acelerar sua arquitetura de microserviços.
Este projeto detalha um sistema robusto de processamento de tarefas em *background* (Worker Pool) em Go, utilizando concorrência nativa e uma arquitetura modular baseada em pacotes para garantir escalabilidade e manutenção.

## 1\. Conceitos Fundamentais e Implementações

O projeto é construído em torno de dois pilares: **concorrência** (usando as ferramentas nativas de Go) e **modularidade** (isolamento de responsabilidades).

| Conceito | Aplicação no Projeto | Detalhe da Implementação |
| :--- | :--- | :--- |
| **Goroutines** | Múltiplas funções (`job.Workers`, Leitor de Resultados, Servidor API) são executadas como goroutines leves. | Permite a execução **simultânea** de milhares de operações com baixo custo de memória, sendo o motor da concorrência. |
| **Channels** | `jobChannel` e `resultChannel`. | **Canais de comunicação** que permitem a transferência segura de dados (`Job` e `JobResult`) entre as goroutines, garantindo que o acesso aos dados seja sincronizado. |
| **Worker Pool** | O conjunto fixo de goroutines (`job.Workers`) que lê as tarefas do `jobChannel`. | Um padrão de concorrência que **limita o consumo de recursos** e gerencia o fluxo de trabalho de uma fila ilimitada de tarefas. |
| **sync.WaitGroup** | Usado no `main.go` para aguardar a inicialização e o fim das goroutines dos Workers e do Leitor de Resultados. | É um contador de goroutines; garante que o programa principal **só encerre** após todos os Workers e o Leitor terem finalizado seus ciclos. |
| **sync.Mutex** | Implementado na struct `monitor.Monitor`. | Um **mecanismo de bloqueio** que protege o acesso concorrente ao *slice* `monitor.Results`, garantindo que apenas uma goroutine de cada vez possa escrever no slice. |
| **Modularização** | Divisão em pacotes (`api`, `job`, `monitor`, `email`, `webhook`). | Separação da lógica de rede, domínio e serviços externos. |
| **Robustez da API** | *Handlers* usam `select` com `time.After(50ms)` no envio para o canal. | Oferece *back-pressure* e retorna `503 Service Unavailable` em caso de sobrecarga. |
| **Segurança** | Credenciais SMTP lidas via `os.Getenv` e `godotenv`. | Evita *hardcoding* de segredos no código-fonte. |

-----

## 2\. Bibliotecas de Terceiros Utilizadas

| Biblioteca | Uso |
| :--- | :--- |
| `github.com/joho/godotenv` | Carregamento de variáveis de ambiente. |
| `gopkg.in/gomail.v2` | Serviço de envio de e-mails via protocolo SMTP. |
| `net/http` e Pacotes Padrão | Criação do servidor Web, manipulação de JSON (`encoding/json`), logs (`log`), etc. |

-----

## 3\. Estrutura de Diretórios e Responsabilidades

O código é organizado em pacotes, seguindo o padrão de isolamento para facilitar a manutenção e os testes.

```
worker-pool-project/
├── main.go               # ORQUESTRADOR: Inicializa canais, workers, monitor e chama api.Run().
├── go.mod                # Define o nome do módulo (ex: 'natan').
└── api/                  # PACOTE: Camada de Rede (Servidor HTTP)
│   └── server.go         # Struct Server, Roteamento e Handlers (handleSubmitJob, handleGetStatus).
└── internal/
    ├── job/              # PACOTE: Lógica de Domínio e Workers
    │   ├── job.go        # Definições das Structs Job e JobResult.
    │   └── worker.go     # A função Workers e a lógica de execução por TaskType.
    └── monitor/          # PACOTE: Coleta e Relatórios de Status
        ├── monitor.go    # Struct Monitor (Mutex + Results) e a Goroutine Leitora.
        └── report.go     # Função ShowEficiency (calcula sucesso/falha com base no Status).
└── pkg/
    ├── email/            # PACOTE: Serviço de Envio de E-mail (Interface para Gomail)
    │   └── service.go    # Função SendEmail.
    └── webhook/          # PACOTE: Serviço de Comunicação Assíncrona (Webhooks)
        └── service.go    # Função SendWebhook.
```

-----

## 4\. Como Rodar o Projeto

### A. Pré-requisitos

1.  Ter o **Go** instalado.
2.  Instalar as dependências do projeto, utilizando o comando:
    ```bash
    go mod tidy
    ```

### B. Configuração de Variáveis de Ambiente

Crie um arquivo chamado **`.env`** na raiz do seu projeto. O projeto usará este arquivo para configurar as credenciais de e-mail de forma segura.

**`.env`**

```
# Configure suas credenciais SMTP aqui (necessário para testes de e-mail)
SMTP_USER="seu-email@example.com"
SMTP_PASS="sua-senha-de-app" 
```

### C. Execução

Inicie o Worker Pool a partir do terminal na raiz do projeto:

```bash
go run main.go
```

### D. Teste das Rotas (Endpoints)

1.  **Submeter uma Tarefa (POST para `/submit_job`)**

    ```bash
    curl -X POST http://localhost:8080/submit_job -H "Content-Type: application/json" -d '{
        "UserID": 101,
        "Email": "cliente@example.com",
        "TaskType": "SEND_WELCOME_EMAIL",
        "CallbackURL": "http://seu-servidor-webhook.com/api/callback" 
    }'
    ```

2.  **Verificar o Status do Pool (GET para `/status`)**

    ```bash
    curl http://localhost:8080/status
    ```