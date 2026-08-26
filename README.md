# Family Finance Ledger

A lightweight, local-first family finance application built with **Go**, **PostgreSQL**, and **Wails**.

Family Finance Ledger is designed to help households track income and expenses, calculate monthly surplus or deficit, measure savings rates, and understand how expenses are distributed between household members.

The application stores financial data locally and can run either as a native desktop application through Wails or as a local Go web server.

---

## Features

* **Income and Expense Tracking**
  Record household income and expenses in a structured PostgreSQL database.

* **Automatic Balance Calculation**
  Calculate total income, total expenses, and the resulting net household balance.

* **Savings Rate Analysis**
  Measure how much of the household's total income is being retained after expenses.

* **Proportional Expense Distribution**
  Determine how much each household member contributes to the total spending.

* **Local-First Architecture**
  Financial information remains stored in a locally managed PostgreSQL database.

* **Native Desktop Interface**
  Desktop application powered by Wails using a Go backend and HTML/CSS/JavaScript frontend.

* **Alternative Web Mode**
  The project also includes a Go `http/template` implementation that can be run as a local web application.

---

## Tech Stack

| Component         | Technology            |
| ----------------- | --------------------- |
| Backend           | Go                    |
| Database          | PostgreSQL            |
| PostgreSQL Driver | `github.com/lib/pq`   |
| Desktop Framework | Wails v2              |
| Frontend          | HTML, CSS, JavaScript |
| Linux WebView     | WebKitGTK             |

---

## Project Structure

```text
family-finance/
├── schema.sql                  # Database schema and initial data
├── main.go                     # Alternative Go web server
│
└── family-finance-app/
    ├── app.go                  # Backend logic and Wails bindings
    ├── main.go                 # Wails application entry point
    ├── wails.json              # Wails configuration
    │
    └── frontend/
        ├── index.html
        ├── src/
        └── ...
```

---

## Requirements

This setup assumes **Arch Linux** or an Arch-based distribution.

Install the required packages:

```bash
sudo pacman -S go postgresql webkit2gtk-4.1 gtk3 base-devel npm
```

You will also need Wails v2.

Install the Wails CLI:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

Make sure your Go binary directory is available in your `PATH`.

For example:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

You can verify the installation with:

```bash
wails doctor
```

---

## PostgreSQL Setup

### 1. Initialize PostgreSQL

If PostgreSQL has not already been initialized:

```bash
sudo -u postgres initdb -D /var/lib/postgres/data
```

### 2. Start PostgreSQL

```bash
sudo systemctl enable --now postgresql.service
```

Check its status:

```bash
systemctl status postgresql.service
```

### 3. Create the Database

Create the `MONEY` database:

```bash
sudo -u postgres createdb MONEY
```

### 4. Import the Schema

From the root of the repository:

```bash
sudo -u postgres psql -d MONEY -f schema.sql
```

---

## Running the Desktop Application

Enter the Wails application directory:

```bash
cd family-finance-app
```

Download the Go dependencies:

```bash
go mod tidy
```

If necessary, install the PostgreSQL driver explicitly:

```bash
go get github.com/lib/pq
```

Start the application in development mode:

```bash
wails dev
```

Wails will launch the application with the Go backend and frontend development environment.

---

## Building the Application

From inside `family-finance-app`:

```bash
wails build
```

The compiled application will be placed in:

```text
family-finance-app/build/bin/
```

Depending on your Wails configuration, the executable should be similar to:

```text
build/bin/family-finance-app
```

Run it with:

```bash
./build/bin/family-finance-app
```

---

## Web Server Mode

The repository also contains a standalone Go implementation based on `net/http` and `html/template`.

From the root directory:

```bash
go run main.go
```

This mode can be useful for testing the financial logic independently from the Wails desktop interface.

---

## Financial Calculations

The application is designed around several household finance metrics.

### Net Balance

```text
Net Balance = Total Income - Total Expenses
```

A positive balance represents a surplus, while a negative balance represents a deficit.

### Savings Rate

```text
Savings Rate (%) = (Net Balance / Total Income) × 100
```

### Individual Expense Share

```text
Member Share (%) = Member Expenses / Total Household Expenses × 100
```

These calculations make it easier to understand both the overall financial situation and the distribution of spending inside the household.

---

## Development

Useful commands:

```bash
# Run the desktop application
wails dev

# Build the desktop application
wails build

# Check Wails dependencies
wails doctor

# Download/update Go dependencies
go mod tidy

# Run the alternative Go server
go run main.go
```

---

## Privacy

Family Finance Ledger follows a local-first approach.

Financial information is stored in the PostgreSQL instance configured on the machine running the application. The project does not require an external cloud database for its core functionality.

Database security therefore depends on the PostgreSQL configuration and permissions of the local system.

---

## Current Scope

The project focuses on:

* household income tracking;
* expense tracking;
* net balance calculations;
* savings-rate analysis;
* proportional spending analysis;
* local financial data storage;
* desktop visualization through Wails.

Possible future improvements include:

* monthly and yearly reports;
* expense categories;
* charts and historical trends;
* recurring transactions;
* CSV import/export;
* budget limits;
* database backup and restore;
* authentication for multi-user environments.

---

## License

Add the license you want to use for this project in a `LICENSE` file.

For example, open-source projects commonly use the MIT, Apache-2.0, or GPL licenses.

# Family Finance Ledger

Um aplicativo local e leve para controle financeiro familiar, desenvolvido com **Go**, **PostgreSQL** e **Wails**.

O Family Finance Ledger foi criado para acompanhar receitas e despesas de uma residência, calcular superávit ou déficit, medir a taxa de economia e analisar como os gastos estão distribuídos entre os membros da família.

Os dados financeiros permanecem armazenados localmente e o projeto pode funcionar tanto como uma aplicação desktop nativa através do Wails quanto como um servidor web local escrito em Go.

---

## Funcionalidades

* **Controle de Receitas e Despesas**
  Registre receitas e gastos familiares em um banco PostgreSQL estruturado.

* **Cálculo Automático de Saldo**
  Calcula a receita total, as despesas totais e o saldo líquido da residência.

* **Análise da Taxa de Economia**
  Mede quanto da renda familiar permanece disponível após o pagamento das despesas.

* **Distribuição Proporcional dos Gastos**
  Calcula qual porcentagem das despesas totais corresponde a cada membro da família.

* **Arquitetura Local-First**
  Os dados financeiros permanecem armazenados em uma instância PostgreSQL administrada localmente.

* **Interface Desktop Nativa**
  Aplicação desktop criada com Wails, utilizando backend em Go e frontend em HTML, CSS e JavaScript.

* **Modo Web Alternativo**
  O projeto também possui uma implementação baseada em `http/template`, permitindo sua execução como aplicação web local.

---

## Tecnologias

| Componente        | Tecnologia            |
| ----------------- | --------------------- |
| Backend           | Go                    |
| Banco de Dados    | PostgreSQL            |
| Driver PostgreSQL | `github.com/lib/pq`   |
| Framework Desktop | Wails v2              |
| Frontend          | HTML, CSS, JavaScript |
| WebView no Linux  | WebKitGTK             |

---

## Estrutura do Projeto

```text
family-finance/
├── schema.sql                  # Schema e dados iniciais do banco
├── main.go                     # Servidor web alternativo em Go
│
└── family-finance-app/
    ├── app.go                  # Regras de negócio e bindings do Wails
    ├── main.go                 # Ponto de entrada da aplicação Wails
    ├── wails.json              # Configuração do Wails
    │
    └── frontend/
        ├── index.html
        ├── src/
        └── ...
```

---

## Requisitos

As instruções abaixo consideram **Arch Linux** ou uma distribuição baseada em Arch.

Instale as dependências:

```bash
sudo pacman -S go postgresql webkit2gtk-4.1 gtk3 base-devel npm
```

Instale também o Wails v2:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

Caso necessário, adicione o diretório de binários do Go ao `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Verifique se todas as dependências do Wails estão instaladas corretamente:

```bash
wails doctor
```

---

## Configuração do PostgreSQL

### 1. Inicializar o PostgreSQL

Caso o PostgreSQL ainda não tenha sido inicializado:

```bash
sudo -u postgres initdb -D /var/lib/postgres/data
```

### 2. Iniciar o Serviço

```bash
sudo systemctl enable --now postgresql.service
```

Verifique o estado:

```bash
systemctl status postgresql.service
```

### 3. Criar o Banco de Dados

Crie o banco `MONEY`:

```bash
sudo -u postgres createdb MONEY
```

### 4. Importar o Schema

Na raiz do repositório:

```bash
sudo -u postgres psql -d MONEY -f schema.sql
```

---

## Executando a Aplicação Desktop

Entre no diretório da aplicação Wails:

```bash
cd family-finance-app
```

Baixe e organize as dependências do projeto:

```bash
go mod tidy
```

Caso necessário, instale explicitamente o driver PostgreSQL:

```bash
go get github.com/lib/pq
```

Execute em modo de desenvolvimento:

```bash
wails dev
```

O Wails iniciará a aplicação utilizando o backend em Go e o ambiente frontend.

---

## Compilando a Aplicação

Dentro de `family-finance-app`:

```bash
wails build
```

O executável compilado será criado em:

```text
family-finance-app/build/bin/
```

Dependendo da configuração do projeto, o arquivo deverá ser semelhante a:

```text
build/bin/family-finance-app
```

Para executá-lo:

```bash
./build/bin/family-finance-app
```

---

## Modo Servidor Web

O repositório também possui uma implementação independente utilizando `net/http` e `html/template`.

Na raiz do projeto:

```bash
go run main.go
```

Esse modo pode ser utilizado para testar a lógica financeira sem depender da interface desktop do Wails.

---

## Cálculos Financeiros

O sistema utiliza algumas métricas básicas para analisar a situação financeira da residência.

### Saldo Líquido

```text
Saldo Líquido = Receita Total - Despesas Totais
```

Um resultado positivo representa superávit. Um resultado negativo representa déficit.

### Taxa de Economia

```text
Taxa de Economia (%) = (Saldo Líquido / Receita Total) × 100
```

### Participação Individual nas Despesas

```text
Participação (%) = Despesas do Membro / Despesas Totais da Casa × 100
```

Esses indicadores permitem visualizar tanto a situação financeira geral quanto a distribuição dos gastos entre os membros da família.

---

## Desenvolvimento

Alguns comandos úteis:

```bash
# Executar aplicação desktop
wails dev

# Gerar build
wails build

# Verificar dependências do Wails
wails doctor

# Organizar dependências Go
go mod tidy

# Executar servidor web alternativo
go run main.go
```

---

## Privacidade

O Family Finance Ledger segue uma abordagem local-first.

As informações financeiras permanecem armazenadas na instância PostgreSQL configurada no computador onde a aplicação está sendo executada. O funcionamento principal do projeto não depende de um banco de dados externo ou serviço de nuvem.

A segurança dos dados depende, portanto, da configuração e das permissões do PostgreSQL e do próprio sistema operacional.

---

## Escopo Atual

Atualmente, o projeto é voltado para:

* controle de receitas familiares;
* controle de despesas;
* cálculo de saldo líquido;
* análise da taxa de economia;
* análise proporcional dos gastos;
* armazenamento local dos dados;
* visualização através de uma aplicação Wails.

Melhorias futuras podem incluir:

* relatórios mensais e anuais;
* categorias de despesas;
* gráficos e histórico financeiro;
* transações recorrentes;
* importação e exportação CSV;
* limites de orçamento;
* backup e restauração do banco;
* autenticação para ambientes multiusuário.

---

## Licença

Adicione a licença escolhida para o projeto em um arquivo `LICENSE`.

Algumas opções comuns para projetos open-source são MIT, Apache-2.0 e GPL.

