# Local AI setup

Install the local tools and models—no compiler, workflow DSL, or application runtime.

## Install everything

Linux x86_64, glibc 2.38+ (for example Ubuntu/Pop!_OS 24.04):

```sh
sh scripts/bootstrap-linux.sh
```

Installs into `~/.local` without sudo:

- **Go 1.27.1** — for future Go development.
- **Ollama 0.40.1** — regular text generation.
- **Ollaya 0.12.0** — local typed decisions, including supported NVIDIA CUDA libraries.
- **Qwen3 0.6B** — text-generation model.
- **Laya English** — decision model.

Existing tools on PATH are reused. The installer starts missing local runtime processes and
downloads both models. Downloads may require several GB of storage. Prerequisites:
`curl`, `tar`, `zstd`, `sha256sum`, and a working NVIDIA driver for GPU acceleration.
It does not install drivers, modify shell configuration, or create system services.
Go/Ollama archives are checksum-verified; Ollaya uses its pinned upstream installer, which
verifies release archives. Review installation scripts before running them.

Add the tools to your current shell:

```sh
export PATH="$HOME/.local/bin:$HOME/.local/share/gollm-toolchain/go/bin:$PATH"
```

## Use the models directly

Text generation:

```sh
ollama run qwen3:0.6b 'Explain Go interfaces briefly'
```

Decision making:

```sh
ollaya run laya:en --preset triage 'I was charged twice. Please refund me.'
```

The APIs listen on `127.0.0.1:11434` (Ollama) and `127.0.0.1:11435` (Ollaya).
No application-specific compiler or decision policy is imposed.

## Restart and diagnostics

The installer starts background processes, not boot-time services. After reboot, run the
installer again (cached models are reused), or start `ollama serve` and `ollaya serve`
in separate terminals.

```sh
sh scripts/doctor.sh
ollama ps
ollaya ps
```

Installer-started process IDs and logs are in `~/.local/share/gollm/`.
Models load on demand; downloading them does not keep them in VRAM. On the RTX 2060,
the previous short-request test allocated about 1.9 GB across both GPU runtimes.
Actual residency depends on available VRAM, context length, and runtime settings.

## Configuration

`GOLLM_PREFIX` changes the tool install prefix. Models use their runtimes' own storage
settings (`OLLAMA_MODELS`, `OLLAYA_MODELS`); changing the prefix does not relocate them.
`GOLLM_GENERATOR_MODEL` and `GOLLM_DECISION_MODEL` override the default models.
Custom running endpoints can be selected with `GOLLM_GENERATOR_URL` and
`GOLLM_DECISION_URL`. If tools are already installed and running, only download models with:

```sh
sh scripts/setup-models.sh
```

The earlier compiler prototype and its locally installed CLI have been removed.
