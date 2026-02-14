# TaskTracker

Basic cli todo
## Instalação

### Usando Make (recomendado)

```bash
make build
```

### Ou manualmente

```bash
go build -o task-cli .
```

### Outros comandos úteis

```bash
make clean    # Remove arquivos gerados
make install  # Instala o binário em /usr/local/bin
make test     # Executa testes
make fmt      # Formata o código
make help     # Mostra todos os comandos disponíveis
```

## Comandos

```bash
# add tarefa
task-cli add "Descrição da tarefa"

# update tarefa
task-cli update <id> "Nova descrição"

# remove tarefa
task-cli delete <id>

# change status
task-cli mark-in-progress <id>
task-cli mark-done <id>

# list tasks
task-cli list
task-cli list done
task-cli list todo
task-cli list in-progress
```