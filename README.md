# Go Expert - Desafio Client-Server-API

Este projeto possui dois programas interligados (**client.go** e **server.go**), com as seguintes funcionalidades:<br>
**server.go**: disponibiliza um endpoint http para obter, através de uma chamada API externa, a cotação atual do dólar, persistindo a informação em banco de dados.<br>
**client.go**: efetua uma chamada ao endpoint do Server, obtendo a resposta com a cotação atual do dólar, e persistindo a informação em arquivo.<br>

## Pré-requisitos

- Instalação do Visual Studio Code (https://code.visualstudio.com/download)
- Instalação do Go (https://go.dev/doc/install)

## Procedimentos iniciais

- Baixar os arquivos do repositório GitHub a partir de https://github.com/kleb-hub/kleb-hub-goexpert_desafio_client_server_api.
- Abrir o conteúdo baixado a partir do Visual Studio Code.
- Abrir uma nova janela de terminal através do menu **Terminal -> New Terminal**
- Acessar a pasta "server" (comando "**cd server"**), e executar o comando "**go mod tidy**" para garantir a consistência das dependências utilizadas.

## Executando o programa "server.go"

- Através do terminal aberto e ainda na pasta **server**, executar o comando "**go run server.go**". Aguardar até que a mensagem "**Iniciando servidor...**" seja exibida no console do terminal. O programa server.go estará pronto para receber requisições a partir da porta 8080.

## Executando o programa "client.go"

- Abrir uma nova janela de terminal através do menu **Terminal -> New Terminal**
- Acessar a pasta "client" ("**cd client"**) e executar o comando "**go run client.go**". Será realizada uma requisição ao servidor localhost através da porta 8080.

## Validando a execução

- Ao executar o programa client.go, e com o programa server.go já executado e aguardando requisições, é possível validar:

    - Criação da base de dados **fcgoexpert.db** na pasta **server** (indicando que a base no SQLite foi criada com sucesso)
    - Logs de sucesso no console do terminal onde está rodando o programa **server.go**, indicando o correto tratamento da requisição:
        - "Requisição recebida"
        - "Processando tratamento API..."
        - "Processando tratamento BD..."
        - "Requisição finalizada"
    - Criação do arquivo **cotacao.txt** na pasta **client** (indicando que o arquivo com o retorno da cotação foi gravado com sucesso)
    - Logs de sucesso no console do terminal onde está rodando o programa **client.go**, indicando que a requisição foi bem sucedida:
        - "A cotação atual do dólar é de: 5.2452"
        - "Processando tratamento API..."
        - "Arquivo criado com sucesso"

- Caso ocorram erros de tempo de limite excedido, tanto no **server.go** como no **client.go**, mensagens de log indicativas serão exibidas no terminal de cada execução, como por exemplo:
    - "Atenção: O tempo limite estabelecido para a chamada da API de Câmbio foi excedido"
    - "Atenção: O tempo limite estabelecido para a chamada do Banco de Dados foi excedido"
    - "Atenção: O tempo limite estabelecido para a chamada da API do Server foi excedido"

- Adicionalmente, é possível validar os dados de cotação sendo gravados na tabela **Cotacao** da base no SQLite, seguindo os passos:
    - Abrir uma nova janela de terminal através do menu **Terminal -> New Terminal**
    - Na pasta **server**, executar o comando: **.\sqlite3.exe .\fcgoexpert.db**
    - No prompt do **sqlite>**, executar o comando: "**select * from Cotacao;**", para visualizar os dados gravados na tabela a cada requisição.