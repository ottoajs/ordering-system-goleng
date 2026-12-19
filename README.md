# Order Management System

**Golang | Modular Monolith | Clean Architecture | Hexagonal Architecture**

## 1. Sobre o projeto

O Order Management System é uma aplicação desenvolvida em Go com o objetivo de gerenciar operações básicas de um sistema de pedidos.

O projeto contempla o gerenciamento de clientes, produtos e pedidos, aplicando conceitos de engenharia de software, arquitetura de aplicações e boas práticas de desenvolvimento.

Além de atender aos requisitos funcionais, o projeto será utilizado como ambiente de aprendizado e aplicação prática de conceitos relacionados à linguagem Go e à arquitetura de software.

## 2. Requisitos funcionais

A aplicação deverá oferecer inicialmente as seguintes funcionalidades:

- Cadastro de clientes.
- Listagem de clientes.
- Cadastro de produtos.
- Listagem de produtos.
- Criação de pedidos.
- Validação básica de entradas.

As funcionalidades serão implementadas progressivamente, respeitando as responsabilidades de cada módulo e camada arquitetural.

## 3. Arquitetura adotada

O projeto utiliza uma combinação de **Clean Architecture e Hexagonal Architecture (Ports and Adapters)**, organizada sob o modelo de **Modular Monolith**.

Essa abordagem foi escolhida para estabelecer uma separação clara entre as regras de negócio, os casos de uso da aplicação e os mecanismos de comunicação com sistemas externos.

### 3.1. Por que adotamos essa arquitetura?

A escolha arquitetural tem como principais objetivos:

- Preservar a independência das regras de negócio.
- Reduzir o acoplamento entre os componentes.
- Facilitar testes e manutenção.
- Permitir a substituição de tecnologias sem comprometer o domínio.
- Organizar a aplicação em módulos com responsabilidades bem definidas.
- Preparar os módulos para uma possível extração futura em serviços independentes.

A Clean Architecture orienta a separação de responsabilidades e a direção das dependências.

A Hexagonal Architecture estabelece a comunicação entre a aplicação e o ambiente externo por meio de portas e adaptadores.

A combinação dessas abordagens permite desenvolver uma aplicação modular, testável e preparada para evoluir sem introduzir prematuramente a complexidade de uma arquitetura distribuída.

### 3.2. Modular Monolith

A aplicação será inicialmente desenvolvida como um monólito modular.

Isso significa que os módulos serão executados dentro de uma única aplicação, mas possuirão fronteiras internas bem definidas.

Cada módulo será responsável pelo seu próprio domínio, casos de uso, contratos e mecanismos de persistência.

Os módulos iniciais serão:

- Customer: gerenciamento de clientes.
- Product: gerenciamento de produtos.
- Order: gerenciamento de pedidos.

A comunicação entre os módulos deverá ocorrer por contratos explícitos, evitando dependências diretas sobre suas implementações internas.

Essa organização permitirá avaliar futuramente a extração de módulos para serviços independentes, caso exista uma necessidade real.

## 4. Organização das responsabilidades

Cada módulo poderá conter as seguintes camadas:

### Domain

Responsável pelas regras essenciais do negócio.

Contém:
- Entities.
- Value Objects.
- Domain Services.
- Domain Factories, quando necessárias.
- Domain Events, quando necessários.
- Regras e invariantes de negócio.

O domínio não deve depender de infraestrutura, banco de dados, HTTP ou frameworks.

### Application

Responsável pela execução e coordenação dos casos de uso.

Contém:
- Application Services.
- Use Cases.
- Input DTOs.
- Output DTOs.
- Inbound Ports.
- Outbound Ports.
- Contratos de repositórios.

Essa camada coordena as operações e define as dependências necessárias para executar os processos da aplicação.

### Adapters

Responsável por conectar a aplicação ao ambiente externo.

Contém:
- HTTP Handlers.
- Request DTOs.
- Response DTOs.
- Mappers.
- Implementações dos repositórios.
- Adaptadores de integração.

### Infrastructure

Responsável por fornecer recursos técnicos à aplicação.

Contém, conforme a necessidade:
- Configurações.
- Conexões com banco de dados.
- Logger.
- Observabilidade.
- Recursos técnicos compartilhados.

## 5. Diretrizes arquiteturais

Durante o desenvolvimento, seguiremos estas diretrizes:

1. O domínio não depende de detalhes externos.
2. A aplicação não depende de protocolos de comunicação ou implementações de persistência.
3. Os contratos são definidos de acordo com as necessidades de quem os utiliza.
4. Os adaptadores implementam os contratos definidos pelas camadas internas.
5. Cada módulo mantém a responsabilidade sobre seus próprios dados.
6. DTOs de transporte não devem ser confundidos com DTOs dos casos de uso.
7. Entidades de domínio não devem ser utilizadas diretamente como modelos de transporte HTTP.
8. As dependências concretas serão conectadas na inicialização da aplicação.
9. Não serão criadas abstrações sem uma necessidade arquitetural ou funcional.
10. Toda decisão técnica relevante deverá ser documentada.

## 6. Estratégia de desenvolvimento

O desenvolvimento será incremental.

Cada funcionalidade será construída e compreendida antes de avançarmos para a próxima.

O processo seguirá esta sequência:

1. Identificar a necessidade.
2. Entender o problema que estamos resolvendo.
3. Definir a responsabilidade arquitetural.
4. Implementar a solução.
5. Documentar as decisões e os componentes.
6. Escrever e executar os testes.
7. Avaliar possíveis melhorias.
8. Avançar para a próxima funcionalidade.

O objetivo não é apenas fazer a aplicação funcionar, mas compreender o propósito de cada componente e sua posição na arquitetura.

## 7. Execução do projeto

Executar a aplicação:

```bash
go run .
```

Compilar a aplicação:

```bash
go build .
```

Executar os testes:

```bash
go test ./...
```

# Testes
Para mostrar um resumo limpo:
```bash
gotestsum --format short -- ./...
```

Para mostrar somente os testes que falharam:
```bash
gotestsum --format failures -- ./...
```


Para mostrar um resumo detalhado:
```bash
gotestsum --format testname -- ./...
```

# Scripts

```bash
chmod +x scripts/db.sh   # só na primeira vez
```

```bash
./scripts/db.sh          # sobe e aplica o que faltar
```

```bash
./scripts/db.sh down     # desliga os bancos
```

## 8. Filosofia do projeto

Construir uma aplicação simples em sua operação, consistente em sua arquitetura e preparada para evoluir.

Cada componente deverá possuir uma responsabilidade clara, cada dependência deverá ter uma justificativa e cada decisão arquitetural deverá contribuir para a qualidade do software.

