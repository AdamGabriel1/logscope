# logscope

Leitor de logs para o terminal. Filtra por nível mínimo e por expressão regular, destaca os níveis com cores e acompanha o arquivo em tempo real.

## Uso

```sh
go build -o logscope .

./logscope -nivel ERROR app.log              # só ERROR, FATAL
./logscope -nivel WARN -grep 'timeout' app.log
./logscope -f -nivel INFO app.log            # acompanha como tail -f
cat app.log | ./logscope -nivel DEBUG        # também lê da entrada padrão
```

- Níveis: `FATAL`, `ERROR`, `WARN` (ou `WARNING`), `INFO`, `DEBUG`, `TRACE`.
- O nível mínimo inclui os mais graves: `-nivel WARN` mostra WARN, ERROR e FATAL.
- Linhas sem nível reconhecido só passam quando não há filtro de nível.
- `-sem-cor` desliga as cores. Sem terminal, as cores ficam desligadas.

## Testes

```sh
go test ./...
```
