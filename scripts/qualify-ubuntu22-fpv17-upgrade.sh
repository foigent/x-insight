#!/usr/bin/env bash
set -euo pipefail
if [ "$#" -ne 2 ] || [ "${GITHUB_ACTIONS:-}" != true ] || [ "${XINSIGHT_CI_EPHEMERAL_HOST:-}" != 1 ] || [ "$(id -u)" -eq 0 ]; then
  echo 'usage: disposable Actions VM: qualify-ubuntu22-fpv17-upgrade.sh CANDIDATE_ARTIFACT CANDIDATE_PAYLOAD' >&2
  exit 2
fi
for path in "$@"; do case "$path" in /*) ;; *) exit 2 ;; esac; done
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CANDIDATE_ARTIFACT="$1"
CANDIDATE_PAYLOAD="$2"
CTL="$CANDIDATE_PAYLOAD/bin/xinsightctl"
QUAL="${RUNNER_TEMP:?}/xinsight-account-upgrade-qualification"
test ! -e "$QUAL"
mkdir -m 0700 "$QUAL"
umask 077
STAGE=preflight
VERIFY_CHECK=""
RESTORE_WORKERS=0
qualification_exit() {
  rc=$?
  trap - EXIT
  if [ "$RESTORE_WORKERS" = 1 ]; then
    sudo systemctl start xinsight-feed.service xinsight-source-facts.service >/dev/null 2>&1 || true
  fi
  if [ "$rc" -ne 0 ]; then
    python3 - "$QUAL/qualification-failure.json" "$STAGE" "$rc" "$VERIFY_CHECK" <<'PY'
import json, pathlib, sys
path, stage, code = pathlib.Path(sys.argv[1]), sys.argv[2], int(sys.argv[3])
assert stage in {'preflight','check_snapshot','check','upgrade','verify'} and 0 < code < 256
failure={'schema_version':'xinsight.ci-account-upgrade-failure.v1','stage':stage,'exit_code':code}
if stage=='verify':
    check=sys.argv[4]
    assert check in {'snapshot','review_body','active_workers','invariants','account_behavior','final_result'}
    failure['verify_check']=check
    marker=path.with_name('verify-assertion-line')
    if check=='invariants' and marker.is_file():
        line=marker.read_text().strip()
        if line.isascii() and line.isdecimal() and 0<int(line)<1000:
            failure['verify_assertion_line']=int(line)
path.write_text(json.dumps(failure,sort_keys=True)+'\n')
PY
  fi
  exit "$rc"
}
trap qualification_exit EXIT
test -f "$CANDIDATE_ARTIFACT" && test -x "$CTL"
test -f "$RUNNER_TEMP/account-upgrade-ci-predecessor.json"
CTL_PATH=/usr/lib/postgresql/16/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
units=(xinsight-feed.service xinsight-source-facts.service)
for unit in "${units[@]}"; do
  test "$(systemctl is-active "$unit")" = active
done
snapshot() {
  sudo env GITHUB_ACTIONS=true XINSIGHT_CI_EPHEMERAL_HOST=1 \
    XINSIGHT_CI_DATABASE_PROFILE="${XINSIGHT_CI_DATABASE_PROFILE:-container}" \
    python3 "$ROOT/scripts/ci-fpv17-upgrade-snapshot.py" > "$1"
}
MANAGED_ACCOUNT_PRESTATE=0
INSTALLED_INPUT="$RUNNER_TEMP/xinsight-fpv15-joint-private/installed-input.json"
if [ "$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["old_schema"])' "$RUNNER_TEMP/account-upgrade-ci-predecessor.json")" -ge 47 ]; then
  MANAGED_ACCOUNT_PRESTATE=1
  sudo env GITHUB_ACTIONS=true XINSIGHT_CI_EPHEMERAL_HOST=1 \
    python3 "$ROOT/scripts/ci-fpv21-account-prestate.py" prepare \
      "$INSTALLED_INPUT" "$QUAL/account-prestate.private.json" \
      > "$QUAL/account-prestate-prepare.json"
fi
# Only the read-only check's equality window is quiesced. Restore both
# workers before the actual upgrade so hostctl must preserve active service.
sudo systemctl stop "${units[@]}"
RESTORE_WORKERS=1
STAGE=check_snapshot
snapshot "$QUAL/before-private.json"
python3 - "$QUAL/before-private.json" "$RUNNER_TEMP/account-upgrade-ci-predecessor.json" <<'PY'
import json, pathlib, sys
before=json.loads(pathlib.Path(sys.argv[1]).read_text())
predecessor=json.loads(pathlib.Path(sys.argv[2]).read_text())
current=before['status']['install_state']['current']
assert predecessor['schema_version']=='xinsight.ci-account-upgrade-predecessor.v1'
assert before['status']['managed'] and before['status'].get('active_journal') is None
assert (current['product_version'],current['database_schema'],current['commit']) in {('0.2.0-dev.fpv17','45','164582cab0e7f169c265c2494d04920c61af833d'),('0.2.0-dev.fpv20','46','08435e0949dfae0ae65497d2e12ca356f6d820f0'),('0.2.0-dev.fpv21','47','6463d980958fae86d975eecde239b9534ec831a5'),('0.2.0-dev.fpv22','47','bd4503a13a46156f8361e56730abef96cc5628bd'),('0.2.0-dev.fpv23','47','82ca877d023058e48c93975c50171f606f8924f2'),('0.2.0-dev.fpv24','47','fa1e64e1d1259c3b7d631baa7794952b0ae72d93'),('0.2.0-dev.fpv25','47','b77fa1d7cff40a9adafe495d1c4951632819a4d3'),('0.2.0-dev.fpv27','49','4d2f53b048f63439fff59f6194946953732ea106'),('0.2.0-dev.fpv28','50','1898b06751c5042cc598f4d4c94fdc20861e7522')}
assert (current['product_version'],current['database_schema'],current['commit']) == (predecessor['old_product'],predecessor['old_schema'],predecessor['old_commit'])
assert before['status']['install_state']['database_schema_current']==current['database_schema']
assert before['release']==current['release_dir']
assert int(before['database']['schema_migrations'].split(':',1)[0])==int(current['database_schema'])
for table in ('source_fact_documents','source_fact_streams','source_content_manifests',
              'review_body_operations','workbench_access_grants'):
    assert int(before['database'][table].split(':',1)[0])>0, table
PY
STAGE=check
sudo env PATH="$CTL_PATH" "$CTL" upgrade --check --artifact "$CANDIDATE_ARTIFACT" > "$QUAL/upgrade-check-private.json"
snapshot "$QUAL/after-check-private.json"
python3 - "$QUAL/before-private.json" "$QUAL/after-check-private.json" "$QUAL/upgrade-check-private.json" \
  "$ROOT/release/d-validation-config.json" "$(git -C "$ROOT" rev-parse HEAD)" <<'PY'
import json, pathlib, sys
before,after,check,config=[json.loads(pathlib.Path(p).read_text()) for p in sys.argv[1:5]]
assert before==after, 'upgrade --check changed installed state, database, key, grants, config or process'
assert check['operation']=='upgrade' and check['supported'] and check['mutating'] is False
assert check['current']['product_version']==before['status']['install_state']['current']['product_version']
assert check['target']['product_version']==config['product_version'] and check['target']['commit']==sys.argv[5]
assert check['current']['database_schema']==before['status']['install_state']['current']['database_schema'] and check['target']['database_schema']==config['database_schema']['current']
assert any(c['name']=='control_credential_lifecycle' and c['status']=='pass' for c in check['checks'])
PY
sudo systemctl start "${units[@]}"
for unit in "${units[@]}"; do test "$(systemctl is-active "$unit")" = active; done
RESTORE_WORKERS=0
for unit in "${units[@]}"; do
  invocation="$(systemctl show "$unit" --property=InvocationID --value)"
  test -n "$invocation"
  printf '%s\n' "$invocation" > "$QUAL/$unit.before-upgrade-invocation"
done
STAGE=upgrade
sudo env PATH="$CTL_PATH" "$CTL" upgrade --artifact "$CANDIDATE_ARTIFACT" > "$QUAL/upgrade-receipt-private.json"
VERIFY_CHECK=snapshot
STAGE=verify
snapshot "$QUAL/after-upgrade-private.json"
VERIFY_CHECK=review_body
sudo /opt/x-insight/current/bin/xinsightctl review-body-config validate > "$QUAL/review-body-validate-private.json"
VERIFY_CHECK=active_workers
for unit in "${units[@]}"; do
  test "$(systemctl is-active "$unit")" = active
  test "$(systemctl show "$unit" --property=InvocationID --value)" != "$(cat "$QUAL/$unit.before-upgrade-invocation")"
done
VERIFY_CHECK=invariants
python3 - "$QUAL/before-private.json" "$QUAL/after-upgrade-private.json" "$QUAL/upgrade-check-private.json" "$QUAL/upgrade-receipt-private.json" "$CANDIDATE_PAYLOAD" > "$QUAL/qualification-base.json" <<'PY'
import collections, hashlib, json, pathlib, sys

def record_assertion(exception_type, exception, traceback):
    if exception_type is AssertionError:
        while traceback.tb_next is not None:
            traceback=traceback.tb_next
        if traceback.tb_frame.f_code.co_filename=='<stdin>':
            marker=pathlib.Path(sys.argv[1]).with_name('verify-assertion-line')
            marker.write_text(str(traceback.tb_lineno)+'\n')
    sys.__excepthook__(exception_type,exception,traceback)

before,after,check,receipt=[json.loads(pathlib.Path(p).read_text()) for p in sys.argv[1:5]]
sys.excepthook=record_assertion
old=before['status']['install_state']['current']; new=after['status']['install_state']['current']
assert receipt['kind']=='upgrade' and receipt['status']=='completed'
assert receipt['before']['commit']==old['commit'] and receipt['after']['commit']==check['target']['commit']
delta_bases={
    '0.2.0-dev.fpv22': ('fpv22','sha256:c8dcd509eaff17cbe8dcbd4fca40da9f19d2f37501195150c0cb9b01d1478c1d'),
    '0.2.0-dev.fpv23': ('fpv23','sha256:4497590a188a6abb90f7e90c1b71d279b7aff4fdde2ec458b48795a19c4feb2d'),
    '0.2.0-dev.fpv24': ('fpv24','sha256:34aa6dd9e9ecff09015fe45c34d22e204bc6ca43c223413f6329bfba9c4aa92c'),
    '0.2.0-dev.fpv25': ('fpv25','sha256:ee028acaa06c1f319bc650926a1641e4dac0ba5c6ab129843edb3c3417bdd081'),
    '0.2.0-dev.fpv27': ('fpv27','sha256:17a31a42222e2efcd7708563385398978a11442d5452cb5596eb1f24b8f1f2bb'),
    '0.2.0-dev.fpv28': ('fpv28','sha256:cbcb8abf8a7bba46828e3c1d40584f93c3db44a846dbbee50ed29cc416b8cb87'),
}
if old['product_version'] in delta_bases:
    basis,digest=delta_bases[old['product_version']]
    assert old['bundle_sha256']==digest
    assert old['artifact_path']==f'/opt/xinsight-ci-artifacts/{basis}.tar.gz'
    assert new['artifact_path']=='/opt/xinsight-ci-artifacts/candidate.tar.gz'
    assert receipt['backup_path'].startswith('/var/backups/x-insight/') and receipt['backup_path'].endswith('.tar')
    assert any(c['name']=='backup' and c['status']=='pass' and c['detail']==receipt['backup_sha256']
               for c in receipt['checks'])
assert after['status']['managed'] and after['status'].get('active_journal') is None
assert new['product_version']==check['target']['product_version'] and new['commit']==check['target']['commit']
assert new['database_schema']==after['status']['install_state']['database_schema_current']==check['target']['database_schema']=='50'
assert after['status']['install_state']['previous']['commit']==old['commit']
assert after['release']==new['release_dir']!=before['release']
assert after['server_invocation']!=before['server_invocation']
assert after['server_exe']==after['release']+'/bin/xinsight-server'
assert after['worker_exes']=={unit:after['release']+'/bin/xinsight-importer'
                              for unit in ('xinsight-feed.service','xinsight-source-facts.service')}
# Poll metadata may advance while the workers are active. Compare immutable
# rows exactly and active cursor counts without demanding timestamp equality.
stable=('workbench_access_grants',
        'work_event_collections','work_event_documents',
        'connector_installation_source_bindings','installation_identity',
        'role_boundary')
assert all(after['database'][table]==before['database'][table] for table in stable)
old_migrations,new_migrations=before['migration_rows'],after['migration_rows']
old_count=int(old['database_schema'])
target_count=int(new['database_schema'])
assert old_count in (45,46,47,49,50) and len(old_migrations)==old_count and len(new_migrations)==target_count
assert new_migrations[:old_count]==old_migrations, 'prior ledger rows changed'
expected_names={46:'000046_add_connector_sync_control',47:'000047_add_local_account_lifecycle',
                48:'000048_publish_investigation_evidence',49:'000049_replay_workbench_members',
                50:'000050_add_media_charge_metadata'}
for version,added in enumerate(new_migrations[old_count:],old_count+1):
    assert added['version']==expected_names[version] and added['dirty'] is False
    expected='sha256:'+hashlib.sha256((pathlib.Path(sys.argv[5])/'migrations'/(expected_names[version]+'.up.sql')).read_bytes()).hexdigest()
    assert added['checksum_sha256']==expected
assert before['database']['schema_migrations'].split(':',1)[0]==str(old_count)
assert after['database']['schema_migrations'].split(':',1)[0]==str(target_count)
assert after['account_inventory']==before['account_inventory' if old_count>=47 else 'legacy_account_inventory'], 'native upgrade changed account identities or password hashes'
if old_count>=47:
    assert before['account_inventory']!=before['legacy_account_inventory'], 'schema47 prestate did not exercise changed live authority'
    assert before['account_ticket_summary']['total']>0 and before['account_ticket_summary']['pending']>0, 'schema47 prestate has no pending ticket'
    assert after['account_ticket_summary']==before['account_ticket_summary'], 'ticket counts changed'
    assert after['account_state_digests']==before['account_state_digests'], 'existing schema47 authority/accounts/tickets changed'
assert after['account_boundary']=={'initialized':True,'roles_separated':True,'function_owner':'xinsight_admin'}, 'private account authority ACL differs'
old_acl,new_acl=before['table_acl_rows'],after['table_acl_rows']
replaced_members='workbench_reading_members'
publication_relations={'evidence_publications','workbench_legacy_reading_members','workbench_replayed_reading_facts'}
workbench_acl=after['workbench_publication_acl']
workbench_relations=publication_relations|{replaced_members}
if old_count>=49:
    assert workbench_relations<=set(old_acl), 'missing established publication relations in predecessor'
    assert new_acl==old_acl, 'upgrade changed the established relation set or table ACL'
    old_workbench_acl=before['workbench_publication_acl']
    assert workbench_acl['owners']==old_workbench_acl['owners'], 'upgrade changed an existing workbench owner'
    assert all(sorted(workbench_acl[k])==sorted(old_workbench_acl[k]) for k in ('tables','columns')), 'upgrade changed existing workbench permissions'
else:
    assert all(name in new_acl and (name==replaced_members or new_acl[name]==acl) for name,acl in old_acl.items()), 'prior table ACL changed'
    new_sync_relations={'connector_sync_controls','connector_sync_slots','connector_sync_runs'} if old_count==45 else set()
    assert set(new_acl)-set(old_acl)==new_sync_relations|publication_relations, 'unexpected older-predecessor ACL additions'
assert workbench_acl['owners']=={name:'xinsight_admin' for name in workbench_relations}
workbench_grants=[[table,role,'SELECT',False] for table in workbench_relations
                  for role in ('xinsight_reader','xinsight_workspace','xinsight_importer')]
workbench_grants.append(['evidence_publications','xinsight_importer','INSERT',False])
assert sorted(workbench_acl['tables'])==sorted(workbench_grants)
assert sorted(workbench_acl['columns'])==[[col,'xinsight_workspace','UPDATE',False] for col in
                                         ('calculated_total_micros','gateway_total_micros')]
privileges=after['sync_privileges']
if old_count>=49:
    assert privileges==before['sync_privileges'], 'upgrade changed existing connector sync permissions'
tables=('connector_sync_controls','connector_sync_slots','connector_sync_runs')
assert privileges['owners']=={name:'xinsight_admin' for name in tables}
expected_tables=[[table,role,'SELECT',False] for table in tables
                 for role in ('xinsight_reader','xinsight_workspace','xinsight_importer')]
expected_tables.append(['connector_sync_slots','xinsight_importer','INSERT',False])
assert sorted(privileges['tables'])==sorted(expected_tables)
columns={'connector_sync_controls':('last_checked_at','last_data_at','last_error'),
         'connector_sync_slots':('owner','token','revision','busy','started_at','ended_at','last_error'),
         'connector_sync_runs':('pages','attempts','state','results','observed_items')}
expected_columns=[[table,column,'xinsight_importer','UPDATE',False]
                  for table,names in columns.items() for column in names]
expected_columns.append(['connector_sync_controls','last_data_at','xinsight_workspace','UPDATE',False])
assert sorted(privileges['columns'])==sorted(expected_columns)
expected_functions=[[name,role,'EXECUTE',False]
                    for name in ('xinsight_sync_scope','xinsight_sync_receiver','xinsight_sync_units')
                    for role in ('xinsight_workspace','xinsight_importer')]
assert sorted(privileges['functions'])==sorted(expected_functions)
for table, rows in before['immutable_rows'].items():
    assert not (collections.Counter(rows)-collections.Counter(after['immutable_rows'][table])), table
for table in ('source_fact_streams','source_content_collections','adapter_import_states'):
    assert int(after['database'][table].split(':',1)[0])==int(before['database'][table].split(':',1)[0])
old_fact,new_fact=before['progress']['source_fact'],after['progress']['source_fact']
old_content,new_content=before['progress']['source_content'],after['progress']['source_content']
old_feed,new_feed=before['progress']['economic_feed'],after['progress']['economic_feed']
assert [r[0] for r in old_fact]==[r[0] for r in new_fact]
assert [r[0] for r in old_content]==[r[0] for r in new_content]
assert [r[0] for r in old_feed]==[r[0] for r in new_feed]
for previous,current in zip(old_content,new_content):
    assert int(current[2])>=int(previous[2]) and int(current[3])>=int(previous[3])
    if int(current[2])==int(previous[2]):
        assert current[1]==previous[1]
if old_fact!=new_fact:
    assert len(after['immutable_rows']['source_fact_documents'])>len(before['immutable_rows']['source_fact_documents'])
if old_content!=new_content:
    assert len(after['immutable_rows']['source_content_manifests'])>len(before['immutable_rows']['source_content_manifests']) or all(int(c[2])==int(p[2]) for p,c in zip(old_content,new_content))
if old_feed!=new_feed:
    assert len(after['immutable_rows']['workbench_economic_facts'])>len(before['immutable_rows']['workbench_economic_facts'])
assert after['files']==before['files'], 'original review-body key or host config changed'
assert any(c['name']=='representative_read' and c['status']=='pass' for c in receipt['checks'])
print(json.dumps({'schema_version':'xinsight.ci-account-upgrade.v1',
                  'classification':'ci_synthetic_not_target','state':'base_checks_verified',
                  'predecessor':old['product_version'],'target':new['product_version'],
                  'database_schema':new['database_schema'],'check_no_side_effects':True,
                  'exact_migration_append_verified':True,'predecessor_ledger_prefix_preserved':True,
                  'accounts_import_preserved':old_count<47,'existing_managed_accounts_preserved':old_count>=47,
                  'private_account_acl_verified':True,'prior_table_acls_preserved':True,
                  'versioned_workbench_acls_verified':True,
                  'history_cursors_ciphertext_grants_preserved':True,
                  'review_body_key_preserved':True,'new_server_invocation_verified':True,
                  'active_workers_restored_by_upgrade':True,
                  'target_commit':new['commit']},sort_keys=True))
PY
if [ "$MANAGED_ACCOUNT_PRESTATE" = 1 ]; then
  VERIFY_CHECK=account_behavior
  sudo env GITHUB_ACTIONS=true XINSIGHT_CI_EPHEMERAL_HOST=1 \
    python3 "$ROOT/scripts/ci-fpv21-account-prestate.py" verify \
      "$INSTALLED_INPUT" "$QUAL/account-prestate.private.json" \
      > "$QUAL/account-prestate-result.json"
fi
VERIFY_CHECK=final_result
python3 - "$QUAL" "$MANAGED_ACCOUNT_PRESTATE" <<'PY_FINAL_RESULT'
import json,pathlib,sys
root=pathlib.Path(sys.argv[1]);result=json.loads((root/'qualification-base.json').read_text())
assert result['state']=='base_checks_verified'
if sys.argv[2]=='1':
    proof=json.loads((root/'account-prestate-result.json').read_text())
    assert proof['schema_version']=='xinsight.ci-schema47-account-prestate.v1'
    assert proof['classification']=='ci_synthetic_not_target'
    assert proof['subject_preserved'] and proof['preexisting_recovery_revision_preserved']
    assert proof['spent_tickets_refused']==2 and proof['pending_ticket_completed_once']
    assert proof['normal_login_after_upgrade'] and proof['new_project_grants']==0
    result['schema47_account_prestate']=proof
result['state']='passed'
with (root/'qualification-result.json').open('x') as output:
    json.dump(result,output,sort_keys=True);output.write(chr(10))
PY_FINAL_RESULT
