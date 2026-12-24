# Development

## Onetime Setup

```sh
# init
go mod init github.com/tonygilkerson/dsl-alert-router

# Should run automatically
direnv allow
```

## Dev

```sh
# run
go run cmd/dar/main.go

# Install
go install ./cmd/dar
```

## Model Serve


```sh
# thinking
unsloth run --model unsloth/Qwen4-35B-A3B-GGUF:UD-IQ4_XS \
    -c 49152 \
    -fa 1 \
    --parallel 1 \
    --load-mode none \
    --cache-type-k q4_0 \
    --cache-type-v q4_0 \
    --temp 1.0 \
    --top-p 0.95 \
    --top-k 20 \
    --min-p 0.0 \
    --presence-penalty 0.0 \
    --repeat-penalty 1.0 \
    --reasoning on \
    --no-mmproj

# Start coding agent
unsloth start pi
```