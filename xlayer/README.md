# XLayer Bridge

XLayer is built on top of upstream repository with several custom features tailored
specifically for X Layer.


## Run with XLayer Erigon

Instead of running with [zkevm-node](https://github.com/0xPolygonHermez/zkevm-node) (which has been archived), we will
run locally with cdk-erigon to act as our L2.

First clone the repo.

```bash
git clone https://github.com/okx/xlayer-erigon.git
```
Then follow the instructions [here](https://github.com/okx/xlayer-erigon/tree/dev/test) to run xlayer-erigon.

Once xlayer-erigon is running, you can `make run-single` to run XLayer bridge as a single service. Alternatively,
you can also do:

```bash
# The local configs have already been tailored to match the configs in xlayer-erigon.
# You must run xlayer-erigon successfully first before performing these commands.
make run-api
make run-push 
make run-task
```

to run each XLayer sub-service independently.

## Testing

1. bridge-ui

You can clone [bridge-ui](https://github.com/0xPolygonHermez/zkevm-bridge-ui/tree/develop), and run the
bridge-ui locally to test (following the README.md).

You will need to import the relevant token before bridging any asset (using Metamask etc.).

```bash
# You can import this token to test the bridge locally.
L1 OKB Token: 0x5FbDB2315678afecb367f032d93F642f64180aa3
L2 WETH Token: 0x95076baf95000f2e67b2f88998a26d82140308ca
L2 admin: 0x8f8E2d6cF621f30e9a11309D6A56A876281Fd534

# OKB (XLayer uses OKB as gas)
POL1_DEPLOYER_ADDRESS="0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"
POL1_DEPLOYER_PRIVATE_KEY="0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
```

2. e2e

SSH into a Linux machine, and run:

```
make test-full # Default e2e test
make test-edge # tests edge cases
```
