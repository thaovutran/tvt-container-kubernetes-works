## A...
```shell
openssl genrsa -out k8s-local-tls.key 2048
openssl req -new -key k8s-local-tls.key -out k8s-local-tls.csr -subj "/CN=*.k8s.local  /OU=MyK8sLocal /O=Kubernetes Local"
openssl x509 -req -in k8s-local-tls.csr -sha256 -days 365 -extensions v3_ca -signkey k8s-local-tls.key -CAcreateserial -out k8s-local-tls.crt
```

## B...
```shell
➜  …/k8s-myprj-01/ssl-selfcert openssl req -x509 -newkey rsa:4096 -sha256 -nodes -keyout my-k8s-tls.key -out my-k8s-tls.crt -subj "/CN=*.k8s.local" -days 365
```

## C...
```shell
➜  …/k8s-myprj-01/ssl-selfcert ll
total 40
-rw-r--r--@ 1 thaovtran  1497946264   1.2K Nov  3 22:58 k8s-local-tls.crt
-rw-r--r--@ 1 thaovtran  1497946264   964B Nov  3 22:58 k8s-local-tls.csr
-rw-------@ 1 thaovtran  1497946264   1.7K Nov  3 22:58 k8s-local-tls.key
-rw-r--r--@ 1 thaovtran  1497946264   1.8K Nov  3 23:14 my-k8s-tls.crt
-rw-------@ 1 thaovtran  1497946264   3.2K Nov  3 23:14 my-k8s-tls.key
-rw-r--r--@ 1 thaovtran  1497946264     0B Nov  4 12:21 readme.md
➜  …/k8s-myprj-01/ssl-selfcert
```