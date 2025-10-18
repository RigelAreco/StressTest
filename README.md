# Go Load Tester - Ferramenta de Teste de Carga via CLI

Uma simples e eficiente ferramenta de linha de comando (CLI) construída em Go para realizar testes de carga em serviços web. A aplicação é conteinerizada com Docker, facilitando sua execução em qualquer ambiente.

O usuário fornece uma URL, o número total de requisições e a quantidade de chamadas simultâneas, e a ferramenta gera um relatório com as métricas de desempenho do teste.

## ✨ Features

- **Execução Concorrente:** Utiliza goroutines para disparar múltiplas requisições HTTP de forma simultânea.
- **Parametrização via CLI:** Todos os parâmetros do teste (`--url`, `--requests`, `--concurrency`) são facilmente configuráveis via linha de comando.
- **Relatório Detalhado:** Ao final da execução, um relatório é gerado com:
    - Tempo total de execução.
    - Total de requisições realizadas.
    - Contagem de respostas com status `HTTP 200 (OK)`.
    - Distribuição de todos os outros códigos de status HTTP recebidos.
- **Conteinerizado com Docker:** Pronto para usar com Docker, garantindo portabilidade e um ambiente de execução consistente.
- **Leve e Rápido:** Construído com Go e uma imagem Docker multi-stage otimizada (`scratch`), resultando em uma imagem final extremamente pequena e eficiente.

## 🤔 Principais Casos de Uso

Esta ferramenta é ideal para desenvolvedores, SREs e equipes de QA que precisam validar a robustez e o desempenho de suas aplicações web.

- **Análise de Desempenho (Benchmarking):**
  Obtenha métricas base sobre o desempenho de uma API ou serviço. Use esses dados como uma linha de base para comparar com futuras alterações no código ou na infraestrutura.

- **Teste de Estresse (Stress Testing):**
  Identifique o ponto de falha da sua aplicação. Aumente gradualmente o número de requisições e a concorrência para descobrir a capacidade máxima que o serviço suporta antes de começar a retornar erros ou apresentar lentidão excessiva.

- **Planejamento de Capacidade (Capacity Planning):**
  Simule picos de tráfego esperados (como durante uma campanha de marketing ou um evento como a Black Friday) para garantir que a infraestrutura atual é capaz de lidar com a demanda.

- **Validação Pré-Deploy:**
  Antes de liberar uma nova versão em produção, execute um teste de carga no ambiente de homologação (staging) para garantir que as alterações não introduziram regressões de performance.

- **Verificação de Performance de APIs Críticas:**
  Isole e teste endpoints específicos que são críticos para a sua aplicação (ex: login, checkout, busca) para garantir que eles permaneçam rápidos e estáveis sob carga.

## 🚀 Como Usar

### Pré-requisitos

- [Docker](https://docs.docker.com/get-docker/) instalado e em execução na sua máquina.

### 1. Construir a Imagem Docker

Clone este repositório, navegue até o diretório do projeto e execute o seguinte comando no terminal:

```sh
  docker build -t DesafioStressTest .