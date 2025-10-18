# Estágio 1: Build
# Usa a imagem oficial do Go para compilar a aplicação.
# Usar uma versão específica garante builds consistentes.
FROM golang:1.21-alpine AS builder

# Define o diretório de trabalho dentro do contêiner.
WORKDIR /app

# Copia os arquivos de gerenciamento de módulos Go.
# Isso aproveita o cache de camadas do Docker: as dependências só
# serão baixadas novamente se go.mod ou go.sum mudarem.
COPY go.mod ./
COPY go.sum ./
RUN go mod download

# Copia todo o código-fonte da aplicação para o diretório de trabalho.
COPY *.go ./

# Compila a aplicação Go, criando um binário estático.
# CGO_ENABLED=0 desabilita o CGO para evitar dependências de bibliotecas C.
# GOOS=linux garante que o binário seja compatível com o sistema do contêiner final.
# -o /load-tester especifica o nome e o local do arquivo de saída.
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /load-tester .


# Estágio 2: Final
# Usa a imagem 'scratch', que é uma imagem vazia do Docker.
# É a menor imagem possível, ideal para binários estáticos, resultando
# em uma imagem final leve e com superfície de ataque reduzida.
FROM scratch

# Copia apenas o binário compilado do estágio 'builder' para a imagem final.
COPY --from=builder /load-tester /load-tester

# Define o comando que será executado quando o contêiner iniciar.
# A aplicação se torna o ponto de entrada do contêiner, e os argumentos
# passados para 'docker run' serão anexados a este comando.
ENTRYPOINT ["/load-tester"]