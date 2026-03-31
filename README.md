# Desafio Client-Server-API (Go Expert)

Este projeto foi desenvolvido para aplicar conhecimentos avançados em **Go**, focando em chamadas HTTP, manipulação de arquivos, persistência em banco de dados e, principalmente, o uso de **Contextos** para controle estrito de timeouts.

## 📝 Descrição do Desafio

O sistema é composto por dois serviços:
1.  **Server.go**: Atua como um orquestrador que consome uma API externa de câmbio, salva os dados em um banco de dados SQLite e expõe o resultado via HTTP.
2.  **Client.go**: Consome o servidor local, extrai o valor atual do dólar e o persiste em um arquivo de texto.

### ⏱️ Regras de Latência (Timeouts)
A aplicação utiliza o pacote `context` para garantir que as operações não excedam os seguintes limites:
* **Chamada à API Externa**: 200ms
* **Persistência no SQLite**: 10ms
* **Resposta do Servidor para o Cliente**: 300ms

---

## 📂 Estrutura de Pastas

```text
desafio-client-server-api/
├── client/
│   └── client.go      # Lógica do cliente e geração do .txt
├── server/
│   └── server.go      # Lógica do servidor, API e banco de dados
├── .gitignore         # Arquivos ignorados pelo Git
├── cotacao.db         # Banco de Dados SQLite (gerado automaticamente)
├── cotacao.txt        # Saída final do cliente: Dólar: {valor}
├── go.mod             # Módulo do projeto
└── go.sum             # Dependências do projeto
```

---

## 🚀 Como Executar o Projeto

### 1. Preparação
Certifique-se de estar na raiz do projeto e execute o comando para organizar as dependências:
```bash
go mod tidy
```

### 2. Iniciar o Servidor
O servidor deve ser iniciado primeiro para que o endpoint `/cotacao` fique disponível na porta `:8080`.

* **Windows:**
    ```powershell
    go run .\server\server.go
    ```
* **Linux / macOS:**
    ```bash
    go run server/server.go
    ```

### 3. Executar o Cliente
Com o servidor rodando, abra um novo terminal e execute o cliente:

* **Windows:**
    ```powershell
    go run .\client\client.go
    ```
* **Linux / macOS:**
    ```bash
    go run client/client.go
    ```

---

## ⚙️ Requisitos Técnicos Implementados

### Servidor (`server.go`)
- **Endpoint**: Exposto em `http://localhost:8080/cotacao`.
- **Consumo de API**: Busca dados em `https://economia.awesomeapi.com.br/json/last/USD-BRL`.
- **Banco de Dados**: Utiliza SQLite para registrar cada cotação recebida.
- **Logs**: Registra no console caso ocorra erro de timeout ou de comunicação.

### Cliente (`client.go`)
- **Requisição**: Solicita os dados ao servidor local.
- **Processamento**: Filtra apenas o campo `bid` (cotação atual).
- **Arquivo de Saída**: Salva o resultado no arquivo `cotacao.txt` no formato `Dólar: {valor}`.

---