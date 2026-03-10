# RedOrBlue WebApp

A simple web application running across multiple Docker containers deployed by [Docker Compose](https://docs.docker.com/compose) as well as [Kubernetes](https://kubernetes.io).

<img src="./photos/redorblue-vote.png" width="50%" height="50%">
<img src="./photos/redorblue-result.png" width="50%" height="50%">


## Pre-requisite
This chart requires the `ingress-nginx` installed in your Kubernetes cluster.

The `redorblue.k8s.local` and `redmanblue.k8s.local` need to be set in the `/etc/hosts` file.
```console
cat /etc/hosts
127.0.0.1       redorblue.k8s.local
127.0.0.1       redmanblue.k8s.local
```

## Getting started

Download [Docker Desktop](https://www.docker.com/products/docker-desktop) for Mac or Windows then enable [Kubernetes](https://kubernetes.io) feature.

This solution uses **Python**, **Node.js**, **Golang**, with **Redis** for messaging and **Postgres** for database storage.

### DockerCompose
The `vote` app will be running at `http://localhost:8080`

The `results` app will be running at `http://localhost:8081`

### Kubernetes
The `vote` app will be running at `https://redorblue.k8s.local`

The `results` app will be running at `https://redmanblue.k8s.local`


## Architecture

<img src="./photos/architecture.png" width="50%" height="50%">

* A front-end web app in [Python](/vote) which lets you vote between two options
* A [Redis](https://hub.docker.com/_/redis/) which collects new votes
* A [Golang](/worker/) worker which consumes votes and stores them in…
* A [Postgres](https://hub.docker.com/_/postgres/) database backed by a Docker volume
* A [Node.js](/result) web app which shows the results of the voting in real time

## Notes

The voting application only accepts one vote per client browser. It does not register additional votes if a vote has already been submitted from a client.
