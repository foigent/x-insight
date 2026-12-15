#!/usr/bin/env bash
set -euo pipefail
if [ "$#" -ne 3 ] || [ "${GITHUB_ACTIONS:-}" != true ] || [ "${XINSIGHT_CI_EPHEMERAL_HOST:-}" != 1 ] || [ "$(id -u)" -eq 0 ]; then
  echo 'usage: disposable Actions VM: prepare-ci-fpv17-predecessor.sh CANDIDATE_ARTIFACT CANDIDATE_PAYLOAD CANDIDATE_TRUST' >&2
  exit 2
fi
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
for path in "$@"; do case "$path" in /*) ;; *) exit 2 ;; esac; done
PREDECESSOR="${XINSIGHT_CI_ACCOUNT_PREDECESSOR:-fpv17}"
case "$PREDECESSOR" in
  fpv17) OLD_COMMIT=164582cab0e7f169c265c2494d04920c61af833d ;;
  fpv20) OLD_COMMIT=08435e0949dfae0ae65497d2e12ca356f6d820f0 ;;
  fpv21) OLD_COMMIT=6463d980958fae86d975eecde239b9534ec831a5 ;;
  fpv22) OLD_COMMIT=bd4503a13a46156f8361e56730abef96cc5628bd ;;
  fpv23) OLD_COMMIT=82ca877d023058e48c93975c50171f606f8924f2 ;;
  fpv24) OLD_COMMIT=fa1e64e1d1259c3b7d631baa7794952b0ae72d93 ;;
  fpv25) OLD_COMMIT=b77fa1d7cff40a9adafe495d1c4951632819a4d3 ;;
  fpv27) OLD_COMMIT=4d2f53b048f63439fff59f6194946953732ea106 ;;
  fpv28) OLD_COMMIT=1898b06751c5042cc598f4d4c94fdc20861e7522 ;;
  *) exit 2 ;;
esac
OLD_SOURCE="${RUNNER_TEMP:?}/installed-${PREDECESSOR}-source"
OLD_SIGNED="$RUNNER_TEMP/installed-${PREDECESSOR}-signed"
OLD_PAYLOAD="$RUNNER_TEMP/installed-${PREDECESSOR}-payload"
CI_TRUST="$RUNNER_TEMP/xinsight-${PREDECESSOR}-ci-trust"
test ! -e "$OLD_SOURCE" && test ! -e "$CI_TRUST"
if [ "$PREDECESSOR" = fpv17 ]; then
  python3 "$ROOT/scripts/reproduce-signed-predecessor-source.py" --check-source-directory fpv17 "$ROOT/compatibility/fpv17-linux-amd64/source"
fi
mkdir -m 0700 "$CI_TRUST"
if [ "$PREDECESSOR" = fpv17 ]; then
(cd "$ROOT"; go run ./cmd/xinsight-release keygen --private-key "$CI_TRUST/signing-key.json" --trust-store "$CI_TRUST/old-trust.json" --created-at 2000-01-01T00:00:00Z)
  XINSIGHT_RELEASE_SIGNING_KEY="$CI_TRUST/signing-key.json" \
    python3 "$ROOT/scripts/reproduce-signed-predecessor-source.py" --build fpv17 "$ROOT/compatibility/fpv17-linux-amd64/source" "$OLD_SOURCE" "$OLD_SIGNED"
  OLD_ARTIFACT="$OLD_SIGNED/xinsight-v0.2.0-dev.fpv17-linux-amd64-$OLD_COMMIT.tar.gz"
  XINSIGHT_RELEASE_TOOL="$OLD_SIGNED/bootstrap/xinsight-release-linux-amd64-$OLD_COMMIT" \
    python3 "$ROOT/scripts/reproduce-signed-predecessor-source.py" --verify fpv17 "$OLD_SOURCE" "$OLD_ARTIFACT" "$CI_TRUST/old-trust.json" "$OLD_PAYLOAD"
else
  # Reuse exact published owner-signed predecessor bytes, no rebuild.
  mkdir -m 0700 "$OLD_SIGNED"
  OLD_TRUST_HASH=be67a9b1502f79784d14688338d1d731b338d92807d9764bb6311855ce8cc8dd
  case "$PREDECESSOR" in
    fpv20)
      OLD_TREE=bd463c9100cf5d6915c7bcbaf4d03e0e499de5c3
      OLD_VERSION=0.2.0-dev.fpv20
      OLD_ARTIFACT_HASH=8bef119b796dac52eadc267717e3ec20ee112c0cf9a33dfd9f05b2129580685f
      OLD_BOOTSTRAP_HASH=e928b71ad83c5c83f2d83c37cbe7def1273197d0858ec874102e941ccc9bb5cb
      gh release download v0.2.0-dev.fpv20 --repo foigent/x-insight --dir "$OLD_SIGNED" \
        --pattern "xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz" \
        --pattern "xinsight-release-linux-amd64-$OLD_COMMIT" --pattern trusted-release-keys.json ;;
    fpv21)
      OLD_TREE=8b070582e191bff1ff96731a5c12ad77b79fac52
      OLD_VERSION=0.2.0-dev.fpv21
      OLD_ARTIFACT_HASH=2cc57a793fd612b91857416e59f031e9a9d7fe209a5d689b7b8e0d697bde5697
      OLD_BOOTSTRAP_HASH=8464d1751a5fb5352cf3798a691e5f68cade489e9892f053c23be81073faf68b
      gh release download v0.2.0-dev.fpv21 --repo foigent/x-insight --dir "$OLD_SIGNED" \
        --pattern "xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz" \
        --pattern "xinsight-release-linux-amd64-$OLD_COMMIT" --pattern trusted-release-keys.json ;;
    fpv22)
      OLD_TREE=2e595f5035376f6d51efbb4911cb6279e8dec924
      OLD_VERSION=0.2.0-dev.fpv22
      OLD_ARTIFACT_HASH=c8dcd509eaff17cbe8dcbd4fca40da9f19d2f37501195150c0cb9b01d1478c1d
      OLD_BOOTSTRAP_HASH=3b2929c459c10434ddbd2f24356fd1b8fd4539e30b14f317b506059e308f95da
      gh release download v0.2.0-dev.fpv22 --repo foigent/x-insight --dir "$OLD_SIGNED" \
        --pattern "xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz" \
        --pattern "xinsight-release-linux-amd64-$OLD_COMMIT" --pattern trusted-release-keys.json ;;
    fpv23)
      OLD_TREE=8e0879573dd1eed6be7c1bcc755c0a41adb9c346
      OLD_VERSION=0.2.0-dev.fpv23
      OLD_ARTIFACT_HASH=4497590a188a6abb90f7e90c1b71d279b7aff4fdde2ec458b48795a19c4feb2d
      OLD_BOOTSTRAP_HASH=d62533b18b8dca3e0f5517e39a28b286cc9a4a37331d3b11f6992a50a3bf804c
      gh release download v0.2.0-dev.fpv23 --repo foigent/x-insight --dir "$OLD_SIGNED" \
        --pattern "xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz" \
        --pattern "xinsight-release-linux-amd64-$OLD_COMMIT" --pattern trusted-release-keys.json ;;
    fpv24)
      OLD_TREE=e9bb6ef6f8dc0b8b1cb816747f0e6af7b9b1c430
      OLD_VERSION=0.2.0-dev.fpv24
      OLD_ARTIFACT_HASH=34aa6dd9e9ecff09015fe45c34d22e204bc6ca43c223413f6329bfba9c4aa92c
      OLD_BOOTSTRAP_HASH=c2762fd67747e743249cc59ba38727aceefc3b8d7493b3dbb4140494d75349ff
      gh release download v0.2.0-dev.fpv24 --repo foigent/x-insight --dir "$OLD_SIGNED" \
        --pattern "xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz" \
        --pattern "xinsight-release-linux-amd64-$OLD_COMMIT" --pattern trusted-release-keys.json ;;
    fpv25)
      OLD_TREE=b0353fdb32049ca2d1f1591c8dfdb15e6e378e71
      OLD_VERSION=0.2.0-dev.fpv25
      OLD_ARTIFACT_HASH=ee028acaa06c1f319bc650926a1641e4dac0ba5c6ab129843edb3c3417bdd081
      OLD_BOOTSTRAP_HASH=7f6e2a726d6f8535b7d848dfebf3442ad24fbea6e38681efdbf2300a6791647f
      gh release download v0.2.0-dev.fpv25 --repo foigent/x-insight --dir "$OLD_SIGNED" \
        --pattern "xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz" \
        --pattern "xinsight-release-linux-amd64-$OLD_COMMIT" --pattern trusted-release-keys.json ;;
    fpv27)
      OLD_TREE=bd3c86dd7c7d5f7d9832afd36b06b5bb8b04374b
      OLD_VERSION=0.2.0-dev.fpv27
      OLD_ARTIFACT_HASH=17a31a42222e2efcd7708563385398978a11442d5452cb5596eb1f24b8f1f2bb
      OLD_BOOTSTRAP_HASH=a40465d4cba693566f3ddd27ff573f10ad6548ae4ca20898e07e4e8dcd327689
      OLD_TRUST_HASH=031e95661bf4d7d94b9d41dffcf03998d702f76c4a30afe858fc06319c48f50c
      gh release download v0.2.0-dev.fpv27 --repo foigent/x-insight --dir "$OLD_SIGNED" \
        --pattern "xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz" \
        --pattern "xinsight-release-linux-amd64-$OLD_COMMIT" --pattern trusted-release-keys.json ;;
    fpv28)
      OLD_TREE=8130c15e4f715d65cdef0118e4705890c4fc361e
      OLD_VERSION=0.2.0-dev.fpv28
      OLD_ARTIFACT_HASH=cbcb8abf8a7bba46828e3c1d40584f93c3db44a846dbbee50ed29cc416b8cb87
      OLD_BOOTSTRAP_HASH=ad4af2f75f7f05da1e613e2eb50596d4640e78c4400d107253f583f285233ffe
      OLD_TRUST_HASH=7563c58760d5eb0fec06d5ca91827b80a3efd1fab62d5bb82a7dac3e1ee33644
      gh release download v0.2.0-dev.fpv28 --repo foigent/x-insight --dir "$OLD_SIGNED" \
        --pattern "xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz" \
        --pattern "xinsight-release-linux-amd64-$OLD_COMMIT" --pattern trusted-release-keys.json ;;
    *) exit 2 ;;
  esac
  test "$(git -C "$ROOT" rev-parse "$OLD_COMMIT^{tree}")" = "$OLD_TREE"
  git -C "$ROOT" worktree add --detach "$OLD_SOURCE" "$OLD_COMMIT"
  test "$(git -C "$OLD_SOURCE" rev-parse HEAD)" = "$OLD_COMMIT"
  test "$(git -C "$OLD_SOURCE" rev-parse 'HEAD^{tree}')" = "$OLD_TREE"
  OLD_ARTIFACT="$OLD_SIGNED/xinsight-v$OLD_VERSION-linux-amd64-$OLD_COMMIT.tar.gz"
  OLD_BOOTSTRAP="$OLD_SIGNED/xinsight-release-linux-amd64-$OLD_COMMIT"
  test "$(sha256sum "$OLD_ARTIFACT" | cut -d ' ' -f1)" = "$OLD_ARTIFACT_HASH"
  test "$(sha256sum "$OLD_BOOTSTRAP" | cut -d ' ' -f1)" = "$OLD_BOOTSTRAP_HASH"
  test "$(sha256sum "$OLD_SIGNED/trusted-release-keys.json" | cut -d ' ' -f1)" = "$OLD_TRUST_HASH"
  cp "$OLD_SIGNED/trusted-release-keys.json" "$CI_TRUST/old-trust.json"
  chmod 0700 "$OLD_BOOTSTRAP"
  XINSIGHT_RELEASE_TOOL="$OLD_BOOTSTRAP" \
    "$OLD_SOURCE/scripts/verify-signed-release.sh" "$OLD_ARTIFACT" "$CI_TRUST/old-trust.json" "$OLD_PAYLOAD" --profile=development-d
fi
test -f "$OLD_ARTIFACT"
# Preserve the original package bytes in a root-owned path readable from the
# installed controller's strict namespace; do not change the frozen old source.
STAGED_OLD_ARTIFACT=/opt/xinsight-ci-artifacts/${PREDECESSOR}.tar.gz
sudo test ! -e "$STAGED_OLD_ARTIFACT"
sudo test ! -L "$STAGED_OLD_ARTIFACT"
sudo install -o root -g root -m 0444 "$OLD_ARTIFACT" "$STAGED_OLD_ARTIFACT"
test "$(sha256sum "$OLD_ARTIFACT" | cut -d ' ' -f1)" = "$(sha256sum "$STAGED_OLD_ARTIFACT" | cut -d ' ' -f1)"
OLD_ARTIFACT="$STAGED_OLD_ARTIFACT"
python3 - "$1" "$2" "$3" "$OLD_SOURCE" "$OLD_ARTIFACT" "$OLD_PAYLOAD" "$CI_TRUST" "$OLD_COMMIT" "$ROOT/release/d-validation-config.json" <<'PY'
import json,os,pathlib,sys
artifact,payload,trust,source,old_artifact,old_payload,private=map(pathlib.Path,sys.argv[1:8])
old_commit=sys.argv[8]
target=json.loads(pathlib.Path(sys.argv[9]).read_text())
current=json.loads(trust.read_text()); old=json.loads((private/'old-trust.json').read_text())
assert current['schema_version']==old['schema_version']=='xinsight.trusted-release-keys.v1'
keys=current['keys']+old['keys']; assert len({k['key_id'] for k in keys})==len(keys)
combined=private/'combined-trust.json'
with combined.open('x') as f: json.dump(dict(schema_version=current['schema_version'],keys=keys),f)
old_matrix=json.loads((old_payload/'release/compatibility-matrix.json').read_text())
new_matrix=json.loads((payload/'release/compatibility-matrix.json').read_text())
assert (old_matrix['product_version'],old_matrix['database_schema']) in {('0.2.0-dev.fpv17','45'),('0.2.0-dev.fpv20','46'),('0.2.0-dev.fpv21','47'),('0.2.0-dev.fpv22','47'),('0.2.0-dev.fpv23','47'),('0.2.0-dev.fpv24','47'),('0.2.0-dev.fpv25','47'),('0.2.0-dev.fpv27','49'),('0.2.0-dev.fpv28','50')}
assert (new_matrix['product_version'],new_matrix['database_schema'])==(target['product_version'],target['database_schema']['current'])
assert old_matrix['product_version'] in new_matrix['supported_upgrade_from_versions']
record=dict(schema_version='xinsight.ci-account-upgrade-predecessor.v1',old_commit=old_commit,old_product=old_matrix['product_version'],old_schema=old_matrix['database_schema'],old_source=str(source),old_artifact=str(old_artifact),old_payload=str(old_payload),
            combined_trust=str(combined),candidate_ctl=str(payload/'bin/xinsightctl'),candidate_artifact=str(artifact))
with (pathlib.Path(os.environ['RUNNER_TEMP'])/'account-upgrade-ci-predecessor.json').open('x') as f: json.dump(record,f)
PY
# It is no longer needed after the immutable CI-only artifact is verified.
if [ "$PREDECESSOR" = fpv17 ]; then
python3 - "$CI_TRUST/signing-key.json" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); assert p.is_file() and not p.is_symlink(); p.unlink()
PY
fi
