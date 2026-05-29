# About

A [Fyne](https://github.com/fyne-io/fyne) on [UEFI](https://en.wikipedia.org/wiki/UEFI) playground.

## Usage (Ubuntu 24.04)

Install the dependencies:

* [Docker](https://docs.docker.com/engine/install/).
* [Visual Studio Code](https://code.visualstudio.com).
* [Dev Container plugin](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers).

Open this directory with the Visual Studio Code Dev Container plugin.

Open `bash` inside the Visual Studio Code Terminal.

Build the demo:

```bash
# see https://github.com/andydotxyz/presentations/tree/main/2025-08-27-GopherCon/demo
git clone https://github.com/andydotxyz/presentations tmp/presentations
pushd tmp/presentations/2025-08-27-GopherCon/demo
unset GOPATH GOROOT
export TAMAGO="/opt/tamago-go/bin/go"
make noosdemo.efi
popd
```

Try the demo in a VM:

**NB** You have to this outside the dev container, in your host.

```bash
pushd tmp/presentations/2025-08-27-GopherCon/demo
install -d tmp/efi/boot
pushd tmp
cp ../noosdemo.efi efi/boot/bootx64.efi
cp /usr/share/OVMF/OVMF_CODE_4M.fd OVMF_CODE.fd
cp /usr/share/OVMF/OVMF_VARS_4M.fd OVMF_VARS.fd
qemu-system-x86_64 \
    -enable-kvm -cpu host,invtsc=on -m 2G \
    -drive "file=fat:rw:$PWD" \
    -drive if=pflash,format=raw,readonly,file=OVMF_CODE.fd \
    -drive if=pflash,format=raw,file=OVMF_VARS.fd \
    -global isa-debugcon.iobase=0x402 \
    -serial stdio -display sdl -vga qxl
popd
rm -rf tmp
popd
```

TODO actually try with our example code.

Build:

```bash
# see https://github.com/usbarmory/go-boot/tree/main/uefi#building-applications
# see https://github.com/usbarmory/go-boot/blob/main/Makefile
unset GOPATH GOROOT
export TAMAGO="/opt/tamago-go/bin/go"
IMAGE_BASE=10000000
TEXT_START=$((16#$IMAGE_BASE + 16#10000))
GOOS=tamago \
GOARCH=amd64 \
$TAMAGO build \
    -tags linkcpuinit,linkramsize,linkramstart,linkprintk,no_animations,release \
    -trimpath \
    -ldflags "-s -w -E cpuinit -T $TEXT_START -R 0x1000"
```
