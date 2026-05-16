# Stress Test CLI

Ferramenta CLI em Go para testes de carga em serviços web. Envia requisições HTTP concorrentes e gera um relatório detalhado.

## Pré-requisitos

- [Docker](https://docs.docker.com/get-docker/) instalado e em execução

## Parâmetros

| Flag            | Descrição                        | Obrigatório |
|-----------------|----------------------------------|-------------|
| `--url`         | URL do serviço a ser testado     | Sim         |
| `--requests`    | Número total de requisições      | Sim         |
| `--concurrency` | Número de chamadas simultâneas   | Sim         |

## Executar via Docker

### Build da imagem

```bash
docker build -t stresstest .
```

### Executar teste

```bash
docker run stresstest --url=http://google.com --requests=1000 --concurrency=10
```

## Exemplo de saída

```
Iniciando teste de carga: http://google.com
Requisições: 1000 | Concorrência: 10

========================================
     RELATÓRIO DE TESTE DE CARGA
========================================
Tempo total:              12.345s
Total de requisições:     1000
Respostas HTTP 200:       950

Distribuição de status HTTP:
  HTTP 200:  950
  HTTP 301:  30
  HTTP 404:  15
  HTTP 500:  3
  Erros:     2
========================================
```
