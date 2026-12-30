# dockyard

TUI para gerenciar Docker no estilo vim/nano, escrita em Go com
[Bubble Tea](https://github.com/charmbracelet/bubbletea) e no SDK oficial do Docker.

Cinco abas: `containers`, `images`, `volumes`, `networks` e `system`.
Atalhos sempre visíveis em vídeo reverso na barra inferior, como no nano.

## Estrutura

```
.
├── cmd
│   └── dockyard
│       └── main.go
├── configs
│   └── config.go
├── go.mod
├── go.sum
├── internal
│   ├── docker
│   │   ├── client.go
│   │   ├── containers.go
│   │   ├── images.go
│   │   ├── networks.go
│   │   └── volumes.go
│   ├── system
│   │   └── stats.go
│   └── tui
│       ├── components
│       │   ├── container_details.go
│       │   ├── container_list.go
│       │   ├── image_list.go
│       │   ├── logs.go
│       │   ├── network_list.go
│       │   ├── status_bar.go
│       │   └── volume_list.go
│       ├── model.go
│       ├── update.go
│       ├── update_test.go
│       └── view.go
└── README.md
```

- `cmd/dockyard/main.go`: valida o daemon com `Ping` e inicia o programa Bubble Tea em tela alternativa.
- `configs/config.go`: lê variáveis de ambiente.
- `internal/docker/`: cliente e operações por recurso.
- `internal/system/stats.go`: coleta e formata informações do daemon e uso de disco.
- `internal/tui/`: modelo, tratamento de teclas/mensagens e renderização.
- `internal/tui/components/`: colunas, linhas, detalhes, logs e barras.

## Requisitos

- Go 1.24.4 ou superior.
- Daemon Docker ativo e acesso ao socket `/var/run/docker.sock` (ou `DOCKER_HOST` remoto).
- Usuário no grupo `docker`, ou `sudo`, para acessar o socket local.

## Rodar

```
go mod download
go run ./cmd/dockyard
```

`go run` compila em um diretório temporário, executa e remove o binário ao sair.

Para gerar um executável permanente:

```
go build -o dockyard ./cmd/dockyard
./dockyard
```

### Variáveis de ambiente

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `DOCKER_HOST` | `unix:///var/run/docker.sock` | Endpoint do daemon |
| `DOCKYARD_REFRESH` | `5` | Intervalo de atualização em segundos |
| `DOCKYARD_ALL` | `1` | `0` oculta containers parados |

`DOCKER_CERT_PATH`, `DOCKER_TLS_VERIFY` e `DOCKER_API_VERSION` também são lidas por `client.FromEnv` para TLS e versão da API.

Exemplo:

```
DOCKYARD_REFRESH=2 DOCKYARD_ALL=0 go run ./cmd/dockyard
```

## Como os dados chegam

O cliente usa `client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())`.
`main.go` chama `Ping` antes de abrir a TUI; se o daemon estiver inacessível, encerra com mensagem de erro.

| Recurso | Chamadas do SDK |
| --- | --- |
| containers | `ContainerList`, `ContainerInspect`, `ContainerLogs`, `ContainerStart`, `ContainerStop`, `ContainerRestart`, `ContainerRemove` |
| images | `ImageList`, `ImageInspect`, `ImageRemove` |
| volumes | `VolumeList`, `VolumeInspect`, `VolumeRemove` |
| networks | `NetworkList`, `NetworkInspect`, `NetworkRemove` |
| system | `Info`, `DiskUsage` |

Logs não-TTY passam por `stdcopy.StdCopy` para separar stdout e stderr; containers com TTY são lidos como stream bruto.

Cada chamada roda dentro de um `tea.Cmd` (goroutine) e devolve um `tea.Msg`, então `Update` nunca bloqueia.
`tea.Tick` recarrega os dados em segundo plano no intervalo configurado.

Erros aparecem em um banner vermelho acima da barra de status sem esconder a lista, e só fecham após qualquer tecla.
Ações destrutivas pedem confirmação com `y`.

## Atalhos

| Tecla | Ação |
| --- | --- |
| `j/k`, `↑/↓` | navegar |
| `g/G`, `Home/End` | topo / fim |
| `ctrl+d`, `ctrl+u` | meia página |
| `Tab` | próxima aba |
| `1`-`5` | ir direto para a aba |
| `/`, `^W` | filtrar (sair com `Esc`, `Enter` ou `^W`) |
| `Enter`, `^O` | inspecionar item selecionado |
| `l`, `^L` | logs do container |
| `s`, `^S` | iniciar / parar container |
| `r` | reiniciar container |
| `d` | remover item (confirma com `y`, cancela com `n`) |
| `a` | alternar containers parados |
| `R`, `^R` | atualizar agora |
| `q`, `^X`, `ctrl+c` | sair |
