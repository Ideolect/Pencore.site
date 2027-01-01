#!/usr/bin/env bash
# Puts the read-only Pencore demo on Azure Container Apps.
# Needs AZURE_SUBSCRIPTION_ID and AZURE_TENANT_ID in the environment, and docker and gh.
#   bash deploy/azure.sh                      build, send and open the demo; run again to repair or update it
#   bash deploy/azure.sh domain pencore.site  connect your own domain with a free certificate
#   bash deploy/azure.sh delete              remove everything this file made
set -Eeuo pipefail
SUB=${AZURE_SUBSCRIPTION_ID:?set AZURE_SUBSCRIPTION_ID}
TENANT=${AZURE_TENANT_ID:?set AZURE_TENANT_ID}
GROUP=pencore-demo
APP=pencore-demo
ENVIRONMENT=pencore-demo-env
REGIONS=${REGIONS:-"centralindia eastus eastus2"}
RELEASE=v1.2.1
AZ=mcr.microsoft.com/azure-cli:2.94.1
NAP=${NAP:-20}
W="$HOME/pencore-azure"
REGISTRY="pencoredemo$(printf %s "$SUB" | sha256sum | cut -c1-8)"
site=$(cd "$(dirname "$0")/.." && pwd)
RUN=${RUN:-"bash deploy/azure.sh"}
stop() { echo; echo "RUK GAYA: $*"; exit 1; }
trap 'echo; echo "RUK GAYA: line $LINENO. Is screen ka screenshot bhejo."' ERR
az() { docker run --rm -i --network host -v "$W/login:/root/.azure" "$AZ" az "$@" --only-show-errors; }

command -v docker >/dev/null || stop "Docker nahi hai. Pehle: apt-get install -y docker.io"
docker info >/dev/null 2>&1 || stop "Docker band hai. Pehle: systemctl start docker"
mkdir -p "$W/login"
chmod 700 "$W" "$W/login"

echo "1/6 Azure login"
if ! az account show -o none 2>/dev/null; then
  echo "   Neeche link aur code aayega. Link kholo, code daalo, Azure wale account se login karo."
  az login --tenant "$TENANT" --use-device-code -o none
fi
az account set --subscription "$SUB"
az account show --query "{account:user.name, subscription:name, state:state}" -o table
policy=$(az rest --method get --url "https://management.azure.com/subscriptions/$SUB?api-version=2021-04-01" --query "[subscriptionPolicies.quotaId, subscriptionPolicies.spendingLimit]" -o tsv | tr '\n' ' ')
echo "   Account type aur spending limit: $policy"
case "$policy" in
  *"Off "*) echo "   DHYAN DO: spending limit Off hai, yaani credits khatam hone par card se kat sakta hai." ;;
  *"On "*) echo "   Spending limit On hai: credits khatam hone par Azure ruk jaata hai, card se nahi katta." ;;
  *) echo "   DHYAN DO: spending limit ka pata nahi chala. Ise card se katne wala hi maano." ;;
esac

if [ "${1:-}" = delete ]; then
  az group delete --name "$GROUP" --yes
  echo "HO GAYA: demo aur uska sab kuch Azure se hata diya."
  exit 0
fi

if [ "${1:-}" = domain ]; then
  D=${2:-}
  [[ "$D" =~ ^[a-z0-9.-]+\.[a-z]+$ ]] || stop "aise chalao: $RUN domain pencore.site"
  fqdn=$(az containerapp show -n "$APP" -g "$GROUP" --query properties.configuration.ingress.fqdn -o tsv)
  ip=$(az containerapp env show -n "$ENVIRONMENT" -g "$GROUP" --query properties.staticIp -o tsv)
  proof=$(az containerapp show -n "$APP" -g "$GROUP" --query properties.customDomainVerificationId -o tsv)
  [ -n "$fqdn" ] && [ -n "$ip" ] && [ -n "$proof" ] || stop "demo abhi Azure par nahi mila. Pehle ise bina domain ke chalao."
  dots=${D//[^.]/}
  if [ "${#dots}" = 1 ]; then
    kind=A; host=@; value=$ip; txt=asuid; way=HTTP
  else
    kind=CNAME; host=${D%.*.*}; value=$fqdn; txt="asuid.$host"; way=CNAME
  fi
  echo
  echo "GoDaddy > $D > DNS me ye do record rakho (isi Name ka purana A ya CNAME record badal do):"
  echo "   Type $kind   Name $host   Value $value"
  echo "   Type TXT   Name $txt   Value $proof"
  echo
  look() { curl -fsS -m 10 "https://dns.google/resolve?name=$1&type=$2&cd=1&edns_client_subnet=8.8.4.0/24" || true; }
  ok=""
  for _ in $(seq 1 90); do
    if look "$D" "$kind" | grep -qF "$value" && look "asuid.$D" TXT | grep -qiF "$proof"; then ok=1; break; fi
    echo "  $(date +%H:%M) record abhi nahi dikhe, intezaar"
    sleep "$NAP"
  done
  [ -n "$ok" ] || stop "aadhe ghante me record nahi dikhe. GoDaddy me dekho, phir yahi command dobara chalao."
  have=$(az containerapp hostname list -n "$APP" -g "$GROUP" --query "[?name=='$D'] | length(@)" -o tsv)
  if [ "$have" = 0 ]; then az containerapp hostname add --hostname "$D" -n "$APP" -g "$GROUP" -o none; fi
  az containerapp hostname bind --hostname "$D" -n "$APP" -g "$GROUP" --environment "$ENVIRONMENT" --validation-method "$way" -o none
  for _ in $(seq 1 60); do
    if curl -fsS -m 10 -o /dev/null "https://$D/healthz" 2>/dev/null; then echo "HO GAYA: https://$D"; exit 0; fi
    sleep "$NAP"
  done
  stop "certificate abhi nahi bana. 1 ghante baad https://$D khol kar dekho."
fi

echo "2/6 Pencore $RELEASE aur sample company"
command -v gh >/dev/null || stop "gh nahi hai"
rm -rf "$W/build"
mkdir -p "$W/build/get"
cp -r "$site/main.go" "$site/go.mod" "$site/Dockerfile" "$site/sample" "$site/web" "$W/build/"
gh release download "$RELEASE" --repo Ideolect/Pencore --pattern pencore-linux-amd64 --pattern SHA256SUMS --dir "$W/build/get"
(cd "$W/build/get" && grep ' \*\?pencore-linux-amd64$' SHA256SUMS | sha256sum -c --quiet -)
mv "$W/build/get/pencore-linux-amd64" "$W/build/pencore"
rm -rf "$W/build/get"
tag=$(cd "$W/build" && find . -type f | LC_ALL=C sort | xargs sha256sum | sha256sum | cut -c1-12)

echo "3/6 Image banata hoon aur yahin chala kar dekhta hoon"
docker build --quiet --platform linux/amd64 -t "$APP:$tag" "$W/build" >/dev/null
docker rm -f pencore-demo-try >/dev/null 2>&1 || true
docker run -d --name pencore-demo-try --cpus 0.25 --memory 512m "$APP:$tag" >/dev/null
good=""
for _ in $(seq 1 60); do
  if docker run --rm --network container:pencore-demo-try "$AZ" curl -fsS -m 5 http://127.0.0.1:8080/v1/overview 2>/dev/null | grep -q headline; then good=1; break; fi
  sleep 1
done
if [ -z "$good" ]; then docker logs --tail 20 pencore-demo-try; fi
docker rm -f pencore-demo-try >/dev/null
[ -n "$good" ] || stop "demo is server par nahi khula"

echo "4/6 Azure me jagah banata hoon"
for p in Microsoft.App Microsoft.ContainerRegistry Microsoft.OperationalInsights; do az provider register --namespace "$p" --wait -o none; done
region=$(az containerapp env list -g "$GROUP" --query "[?name=='$ENVIRONMENT'].location | [0]" -o tsv 2>/dev/null || true)
if [ -z "$region" ]; then
  az group create --name "$GROUP" --location "${REGIONS%% *}" -o none
  for r in $REGIONS; do
    echo "   region $r"
    if az containerapp env create -n "$ENVIRONMENT" -g "$GROUP" --location "$r" --logs-destination none -o none 2> "$W/region.log"; then region=$r; break; fi
    tail -n 3 "$W/region.log"
    az containerapp env delete -n "$ENVIRONMENT" -g "$GROUP" --yes -o none 2>/dev/null || true
  done
fi
[ -n "$region" ] || stop "Azure ne kisi region me jagah nahi di. Upar ki line ka screenshot bhejo."
region=$(printf %s "$region" | tr -d ' ' | tr '[:upper:]' '[:lower:]')
if ! az acr show -n "$REGISTRY" -g "$GROUP" -o none 2>/dev/null; then
  az acr create -n "$REGISTRY" -g "$GROUP" --location "$region" --sku Basic --admin-enabled false -o none
fi

echo "5/6 Image Azure ko bhejta hoon"
server="$REGISTRY.azurecr.io"
az acr login -n "$REGISTRY" --expose-token --query accessToken -o tsv | tr -d '\r\n' | docker login "$server" --username 00000000-0000-0000-0000-000000000000 --password-stdin >/dev/null 2>&1
docker tag "$APP:$tag" "$server/$APP:$tag"
docker push --quiet "$server/$APP:$tag" >/dev/null
docker logout "$server" >/dev/null

echo "6/6 Demo kholta hoon"
if az containerapp show -n "$APP" -g "$GROUP" -o none 2>/dev/null; then
  az containerapp registry set -n "$APP" -g "$GROUP" --server "$server" --identity system -o none
  az containerapp update -n "$APP" -g "$GROUP" --image "$server/$APP:$tag" -o none
else
  az containerapp create -n "$APP" -g "$GROUP" --environment "$ENVIRONMENT" --image "$server/$APP:$tag" \
    --registry-server "$server" --registry-identity system --ingress external --target-port 8080 \
    --cpu 0.25 --memory 0.5Gi --min-replicas 1 --max-replicas 1 -o none
fi
fqdn=$(az containerapp show -n "$APP" -g "$GROUP" --query properties.configuration.ingress.fqdn -o tsv)
[ -n "$fqdn" ] || stop "Azure ne demo ka address nahi diya. Isi command ko dobara chalao."
for _ in $(seq 1 45); do
  if curl -fsS -m 15 "https://$fqdn/v1/overview" 2>/dev/null | grep -q headline; then
    refused=$(curl -s -m 15 -o /dev/null -w '%{http_code}' -X POST "https://$fqdn/v1/console/findings")
    [ "$refused" = 403 ] || stop "demo khula par badalne ki request ka jawab $refused aaya, 403 aana chahiye. Mujhe batao."
    echo
    echo "HO GAYA: https://$fqdn"
    echo "Domain jodne ke liye: $RUN domain pencore.site"
    exit 0
  fi
  sleep "$NAP"
done
az containerapp revision list -n "$APP" -g "$GROUP" --query "[].{name:name, state:properties.runningState, health:properties.healthState}" -o table || true
stop "demo 15 minute me nahi khula. Is screen ka screenshot bhejo."
