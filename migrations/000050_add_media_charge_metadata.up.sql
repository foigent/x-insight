-- Keep the existing source streams and observation bytes. The new profile
-- may be operated only through an explicit managed source registration.
ALTER TABLE source_fact_streams DROP CONSTRAINT source_fact_streams_profile_check;
ALTER TABLE source_fact_streams ADD CONSTRAINT source_fact_streams_profile_check CHECK(profile IN (
  'unirouter.execution-context.v1','unirouter.execution-identity.v1','unirouter.cost-basis.v1',
  'unirouter.runtime-observation.v1','unirouter.attempt-observation.v1','unirouter.capability-snapshot.v1',
  'unirouter.policy-observation.v1','unirouter.destination-observation.v1','unirouter.media-charge.v1'));

ALTER TABLE source_observation_documents DROP CONSTRAINT source_observation_documents_profile_check;
ALTER TABLE source_observation_documents ADD CONSTRAINT source_observation_documents_profile_check CHECK(profile IN (
  'unirouter.runtime-observation.v1','unirouter.attempt-observation.v1','unirouter.capability-snapshot.v1',
  'unirouter.policy-observation.v1','unirouter.destination-observation.v1','unirouter.media-charge.v1'));

ALTER TABLE source_observation_documents DROP CONSTRAINT source_observation_documents_source_json_check;
ALTER TABLE source_observation_documents ADD CONSTRAINT source_observation_documents_schema_check CHECK((
  CASE WHEN profile='unirouter.media-charge.v1'
    THEN source_json->>'schema_version'=profile AND observation_kind='media_charge' AND subject_kind='media_job'
    ELSE source_json->>'schema_version'='unirouter.source-observation.v1'
  END
) IS TRUE);
