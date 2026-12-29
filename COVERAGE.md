# Forward API typed coverage

This file is generated from `coverage_manifest.json`; run `go generate ./...` to refresh it. The manifest was derived from Skyforge docs/forward-api-sdk-migration-audit.md plus the corrections appended there on 2026-08-05; 2026-09-06: access control, SAML settings and user roles added after diffing every route Skyforge sends against this manifest; 2026-09-07: controller-managed setup guests -- ManagedDevice plus the setup PATCH that declares them; 2026-09-11: Software Central deployment artifacts for the vSphere Forward-VM lane; 2026-09-12: /api/cve-index (GET body + view=metadata, PUT ?sha=, DELETE) from CveIndexCloudController, for the CVE index sync that used to be curl.; 2026-09-13: trusted-certificates List/Add/Apply/Delete added for forwardEnsureCollectorCATrust (cloud-proxy MITM CA trust + per-collector apply dispatch), replacing the disabled org-global-apply belief in forward_client_cloud.go.; 2026-09-14: change-set commits (Predict.Commit) for the cloud-predict change loop.; 2026-09-23: org-property surface for the live Experimental card -- GET /api/orgs/{orgId}/config (Organization, DescribeOrganization), PUT/DELETE /api/global-config/{property}. Audit rows C028-C030.; 2026-09-27: dead routes removed after checking every route against the Spring mappings at primary 15398425a69 and stable 67e89c87124 -- JumpServers.Create onto /jumpServers (NewJumpServer body), Backups onto /api/backup-settings + /api/backups, and deleted: Collections.List/Progress, Collectors.Get, Collectors.StartLegacy, Browser.LoginAPI/PublicCSRFLegacy, Integrations.PutServiceNow.; 2026-09-27: every request-issuing exported service method mapped (coverage_completeness_test.go now fails on any that is not), including kind-dependent methods that send several routes (SyntheticNodes Get/Put/Delete/List) and composites that send their callees' routes (Diffs.MaterialSummary, Snapshots.Get/Operation, CollectorTasks.StartOperation, Properties.DescribeOrganization now also lists GET /api/global-config).; 2026-09-27: Snapshots.Get reads the listing only -- GET /api/networks/{networkId}/snapshots/{snapshotId} is not mapped at primary 15398425a69 or stable 67e89c87124.; 2026-09-28: change-demo review surface for the Skyforge changedemo SDK migration -- Diffs.Checks (per-type check diff rows), Diffs subnet-connectivity summary + wait + view=locations/locationPair, Predict.StageBGPAdvertisements (action=bulkAdd), Predict.ListChangeSetChecks (change-set checks per snapshot), Predict.ValidateCommands (devices/{d}/commands?action=validate); every route checked against the Spring mappings at primary 15398425a69 and stable 67e89c87124 (Skyforge forwardrawgate routes tables).; 2026-09-29: org-admin user lifecycle for workshop seat provisioning -- POST/GET /api/users (Users.Create/List; /api/orgs/{orgId}/users is support-admin only), per-network roles /api/users/{userId}/roles/network/{networkId}[/{role}], another user's tokens /api/users/{userId}/tokens[/{tokenName}], and GET /api/software/client for the headless collector, from UserController and ReadOnlyClientSoftwareController.; 2026-09-29: NQERepository.GetQueryByID -- GET /api/nqe/queries/{queryId}/source-code?commitId= (NqeLibController.getQuerySourceCode, mapped at primary 15398425a69 and stable 67e89c87124): a committed query by stable id at a commit, for the change demo state families (the raw read it replaces, GET .../commits/{id}/queries with no path, is mapped on neither build).; 2026-09-29: NQE.ListQueries corrected to GET /api/nqe/queries (NqeLibController.java:262 on primary 15398425a69 and stable 67e89c87124) -- the code has always sent that route, while the manifest said GET /api/nqe/repos/fwd/commits/head/queries, so route liveness checked a route the method never calls. coverage_routes_test.go now drives every manifest symbol against a recording server and fails on any request the manifest does not declare for it.; 2026-09-30: Snapshots.Metrics (GET /api/snapshots/{snapshotId}/metrics) and Snapshots.Exceptions (GET /api/snapshots/{snapshotId}/exceptions?view=json), SnapshotController on primary 15398425a69 and stable 67e89c87124, for the Forward Skills collection-failure investigation.; 2026-09-30: Devices.Missing -- GET /api/networks/{networkId}/missing-devices?snapshotId= (DeviceController.getMissingDevices, published; primary 15398425a69 and stable 67e89c87124), for the Forward Skills collection-failure investigation.; 2026-09-30: Vulnerabilities.List (GET /api/networks/{networkId}/vulnerabilities?v=2, getVulnerabilities), Vulnerabilities.ListByOS (the same route without v=2, getOsVulnerabilities) and Vulnerabilities.Get (GET /api/networks/{networkId}/vulnerabilities/{cveId}, getVulnerability) -- the published Vulnerability Analysis API (fwd/api/apis/vulnerability-analysis.yaml), VulnerabilityAnalysisController on primary 15398425a69 and stable 67e89c87124.; 2026-09-30: Aliases.List (GET /api/snapshots/{snapshotId}/aliases), Checks.ListPredefined (GET /api/predefinedChecks), Networks.L7Applications (GET /api/l7-applications) -- all published, on primary 15398425a69 and stable 67e89c87124; Diffs.Files joins GET /api/diffs/{a}/{b}/files (the changed-file listing; Forward has no diff-text route) and Devices.DownloadFileHead joins the device file download (a client-side cap, since the route does not honor Range).; 2026-10-01: DeviceTags.RemoveBatchFrom joins the device-tags POST route (action=removeBatchFrom, the undo of AddBatchTo; operationId removeDeviceTagsFromDevices). 2026-10-01: SyntheticNodes.SetQuery (PATCH queryId on the internet, intranet and L3 VPN node routes; preview, FWD-37393).; 2026-10-01: SyntheticNodes.ComputeQuery (POST ?action=computeNqeBasedConnections&queryId= on the internet-node, intranet-nodes and l3-vpns routes, a dry run of a node's NQE query) and SyntheticNodes.CompatibleQueries (GET /api/synthetic-device-queries?type=&networkId=) -- preview, on primary 15398425a69 and stable 67e89c87124. 2026-10-01: SyntheticNodes.ComputeConnections, ListQueries, InternetConnectionSuggestions and the L2 VPN and adjacent network kinds (preview, FWD-37393).; 2026-10-01: L2 VPN and adjacent-network kinds on SyntheticNodes (Get, List, SetQuery, ComputeQuery, Delete; Put refuses them, their connection shapes are not modelled), CompatibleQueries for all five kinds, and SyntheticNodes.InternetConnectionSuggestions (GET /api/networks/{networkId}/internet-node/connection-suggestions) -- preview, on primary 15398425a69 and stable 67e89c87124.; 2026-10-01: WanCircuits (List, Get, Put, Patch, Delete, ReplaceAll; the published WAN Circuits API) and backdate -- POST ?op=backdate&snapshotId= on internet-node, intranet-nodes, l3-vpns, l2-vpns, adjacent-networks (SyntheticNodes.Backdate) and wan-circuits (WanCircuits.Backdate), ?action=backdate on link-overrides (Topology.BackdateLinkOverrides); each invalidates every snapshot from the one named onward. All on primary 15398425a69 and stable 67e89c87124.; 2026-10-01: SyntheticNodes.SetInternetExcludedSubnets joins PATCH /api/networks/{networkId}/internet-node ({"subnetsToExclude": [...]}, published InternetNodePatch); SyntheticNode carries the internet node's translations and subnetsToExclude so a Put no longer wipes them.; 2026-10-01: Snapshots.Progress (GET /api/snapshots/{snapshotId}/progress, SnapshotProgressReport) and Snapshots.ProcessEstimate (GET /api/snapshots/{snapshotId}/processEstimate, ProcessEstimate) -- preview, on primary 15398425a69 and stable 67e89c87124.; 2026-10-01: Snapshots.ComputeAdvancedReachability joins POST /api/snapshots/{snapshotId} (action=computeAdvancedReachability, published computeAdvancedReachability).; 2026-10-01: collection diagnostics -- Snapshots.Logs (GET /api/snapshots/{snapshotId}/logs), Snapshots.CollectionLog (GET .../collection-log), Snapshots.ExceptionsText (the plain-text GET .../exceptions), Snapshots.CollectionMetrics (GET /api/networks/{networkId}/collection-metrics) and Snapshots.CollectionExceptions (GET /api/collector/exceptions?snapshotId=) -- preview, on primary 15398425a69 and stable 67e89c87124.; 2026-10-01: Endpoints.GetProfile (GET /api/endpoint-profiles/{profileId}, published getEndpointProfile) and Endpoints.ApprovedCLICommands (GET /api/approved-cli-commands, CliCommandsController) -- on primary 15398425a69 and stable 67e89c87124; EndpointProfile now carries the full CLI/SNMP/HTTP definitions.; 2026-10-01: Endpoints.CreateProfileDefinition joins POST /api/endpoint-profiles (any type, ?type=CLI|SNMP|HTTP) and Endpoints.DeleteProfile (DELETE /api/endpoint-profiles/{profileId}, published deleteEndpointProfile), on primary 15398425a69 and stable 67e89c87124.; 2026-10-01: CollectionSchedules.List/Get (GET /api/networks/{networkId}/collection-schedules[/{scheduleId}], published), on primary 15398425a69 and stable 67e89c87124.; 2026-10-01: NQERepository.History (GET /api/nqe/queries/{queryId}/history) and NQERepository.CommitDryRun (POST /api/nqe/repos/org/commits?dryRun=true[&snapshotId=]) -- preview, on primary 15398425a69 and stable 67e89c87124.; 2026-10-01: user and access management for forward-skills RBAC -- Users.CurrentSession/Get/ListWithRoles(view=roles)/TwoFactorStatuses(view=2fa)/RolesDirect(type=directlyAssigned)/Patch/BulkSetEnabled (PATCH /api/users)/Reset2FA (DELETE /api/users/{userId}/2fa)/GrantOrgAdmin/RevokeOrgAdmin, AccessControl.GroupNames/DeviceAccessLabelNames (view=names)/SetGroupNetworkRole (POST /api/access-control-groups/{groupId}/network-roles/{networkId})/AddLabels/RemoveLabels (PATCH /api/access-control-groups) -- UserController/AccessController/DeviceAccessLabelController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-01: Users.Delete joins DELETE /api/users/{userId} (published deleteUser) for an org admin's own credential.; 2026-10-01: NQE drafts -- NQERepository.EditQuery (POST ?action=editQuery {sourceCode, basis}), DiscardChange (DELETE ?path=), DiscardChanges (POST ?action=bulkDiscard {paths}), ListDrafts (GET) and GetDraft (GET ?path=) on /api/users/current/nqe/changes -- NqeLibController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: Data Files -- DataFiles.List/Content(view=content)/ListForNetwork/InferSchema(action=inferSchema)/Schema/Add (multipart request+file)/AddToNetwork/RemoveFromNetwork -- DataFileController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: Data Connectors (published data-connectors.yaml) -- DataConnectors.List/Get (?with=status,testResult)/Add/Update/Delete/Test (?action=test) -- DataConnectorController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: NQE.Schema and NQE.SchemaAt (?snapshotId=) -- GET /api/nqe/schema raw InlinedType (NqeController.getSchemaTree), on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: Vulnerabilities.ListDevices -- GET /api/networks/{networkId}/device-vulnerabilities (?severity, age, exploit, snapshotId) -- VulnerabilityAnalysisController.getDeviceVulnerabilities, on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: Collectors.GetSettings and GetOrganizationSettings -- GET /api/collectors/{collectorId}/collection-settings and GET /api/collection-settings (stored values, nil means default) -- CollectionController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: AuditLogs.List -- GET /api/audit-logs (startTime, endTime, remoteIp, userId, impersonatorId, httpMethod, targetUri, httpResponseCode, limit, offset) -- AuditLogController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: CollectorTasks.SnapshotProgress (GET /api/collector-tasks?snapshotId=), SubTasksAt (?view=subtasks&at=) and GetWithSubTasks (?for=ui&max=) -- CollectorTaskController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: Networks.GetSnapshotRetentionPolicy / SetSnapshotRetentionPolicy (GET and PUT /api/networks/{networkId}/snapshotRetentionPolicy), Networks.PreviewSnapshotRetention (POST .../trigger?dryRun=true only) -- SnapshotRetentionController; DataFiles.Delete (DELETE /api/data-files/{dataFileName}) -- DataFileController; on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: Aliases.Get, Put (create or replace) and Deactivate -- GET, PUT and DELETE /api/snapshots/{snapshotId}/aliases/{name}, the published Aliases API (fwd/api/apis/aliases.yaml), AliasController on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: DataFiles.Patch (PATCH /api/data-files/{dataFileName}), ReplaceContent (POST, multipart file + headerRow) and AssessReplacement (POST ?action=assess) -- DataFileController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-02: Endpoints.UpdateProfile (PATCH /api/endpoint-profiles/{profileId}, the CLI-, SNMP- and HTTP- routes), DeviceTags.UpdateTag and DeleteTag (PATCH and DELETE /api/networks/{networkId}/device-tags/{tagName}) -- EndpointProfileController and DeviceTagController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-04: CollectionSchedules.Create, Replace and Delete -- POST .../collection-schedules, PUT and DELETE .../collection-schedules/{scheduleId}, the published Collection Schedules API (collection-schedules.yaml), CollectionScheduleController on primary 15398425a69 and stable 67e89c87124.; 2026-10-04: Licensing.List and TierAndStatus -- GET /api/licenses and GET /api/licenses?view=status, the signed-in organization's own licenses and tier (LicenseController), on primary 15398425a69 and stable 67e89c87124.; 2026-10-04: Snapshots.Export joins POST /api/snapshots/{snapshotId} (exportSnapshotSubset, published): a streaming export with obfuscationKey, obfuscateNames, include/exclude devices and ?only=CONFIG, written to an io.Writer -- SnapshotExportController on primary 15398425a69 and stable 67e89c87124.; 2026-10-04: Backups.ListBackups (GET /api/backups), BackupProgress (?view=progress), LastRestoreResult (?view=lastRestoreResult), CancelOperation (POST ?action=cancel), DeleteBackup (DELETE /api/backups/{backupId}), RestoreSnapshot (POST /api/snapshots/{snapshotId}?action=restore) and SnapshotRestoreStatus (GET ?view=restoreStatus) -- ClusterBackupRestoreController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-04: Networks.CloudObjects, CloudObject and CloudObjectFiles -- GET /api/networks/{networkId}/cloud-objects[/{objectId}[/files]] -- CloudObjectController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-04: unpublished reads -- Dashboards.List/Defaults/Get/DisplaySettings (DashboardController), Scorecards.ForSnapshot/Definitions/Trends/KPICategories/KPICategoryDefinitions (ScorecardController), Checks.ChecksReport and CheckCategoryReport (CheckController, .xlsx) -- on primary 15398425a69 and stable 67e89c87124.; 2026-10-04: Locations.Get, Patch and Delete -- GET, PATCH and DELETE /api/networks/{networkId}/locations/{locationId} (published network-locations.yaml; deviceGlobs is Forward's hidden field) -- LocationController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-04: Locations.Atlas (GET /api/networks/{networkId}/atlas, published getAtlas: device to location id) and Locations.AtlasByLocation (?v=2, unpublished: devices grouped by location with anchored and dynamic-match lists) -- LocationController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-05: Snapshots.Unfavorite (PATCH /api/snapshots/{snapshotId}?action=unfavorite), Locations.DeleteCluster, Integrations.DeleteRapid7, Integrations.UpdateInfoblox/DeleteInfoblox, JumpServers.Update/Delete and Banners.Delete -- SnapshotController, LocationController, EndHostScannerController, InfobloxController, NetworkSetupController and CustomBannerController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-05: Endpoints.AssessCLICommands and UpdateApprovedCLICommands (POST /api/approved-cli-commands?action=assess|update) -- CliCommandsController, on primary 15398425a69 and stable 67e89c87124.; 2026-10-05: Networks.SecurityZones (GET /api/networks/{networkId}/security-zones) -- SecurityAnalysisController.getSecurityZones, on primary 15398425a69 and stable 67e89c87124.; 2026-10-07: CloudAccounts.Patch (PATCH /api/networks/{networkId}/cloudAccounts/{accountName} with presence semantics) -- CloudAccountController.updateCloudAccount, UpdateAwsAccountRequest.; 2026-10-08: Jobs.ListActive/ListCompleted (GET /api/jobs/active, /api/jobs/completed, JobsController.getActiveJobInfos/getCompletedJobInfos) and Jobs.Cancel (DELETE /api/jobs/{cancelLink}, JobsController.cancelJob) -- gated by ADMINISTER_SYSTEM, granted to OrgRole.ADMIN -- for AIOps auto-recovery from a wedged NQE/compute job instead of restarting the worker pod.; 2026-10-13: Collectors.ResetKey (POST /api/orgs/current/collectors/resetPassword, ClientController.resetCollectorPassword, @RequiresUser) for terraform-provider-forward key rotation; the registration key decoder is client-side. 2026-10-14: Diffs.ACLDevices (GET .../acl, DiffController.getAclDiffStats: per-device change counts) and Diffs.DeviceACL (GET .../acl/devices/{deviceName}, getDeviceAclDiff: the added/deleted/modified entries), on primary 15398425a69 and stable 67e89c87124 by route-check. 2026-10-14: CloudAccounts.GetAWSCapCredential (GET /api/networks/{networkId}/aws-cap-credentials/{credentialId}, CloudAccountController.getAwsCapCredential; read only, the .p12 certificate is dropped from the result) for forward-skills inspect-collection, on primary 15398425a69 and stable 67e89c87124 by route-check. 2026-10-14: a 404 no longer reads as ErrNetworkNotFound from the apiUrl in its body. 2026-10-15: CloudAccounts.NewlyDiscovered (GET /api/networks/{networkId}/cloudAccounts?view=newlyDiscovered, getNewlyDiscoveredAccounts) and CloudAccounts.Discover (POST .../cloudAccounts/{accountName}/discovery, getExistingCloudAccountDiscoveryResult: lists every portal account, Azure subscription or GCP project the stored credentials see), for forward-skills CAP and cloud-coverage checks; route-check at the pins. 2026-10-15: Banners.Announcement (GET /api/system-announcement, SaasAnnouncementController; SaaS only) and Banners.CriticalStates (GET /api/critical-states, NotificationController.getCriticalStates) for the forward-skills banner reads; route-check at the pins. 2026-10-15: NQE.ExplainQuery and ExplainPath (POST /api/internal/nqe/queries/{queryId}/explain and /api/internal/users/current/nqe/queries/explain, NqeController.explainCommittedQuery/explainInUserWorkspace, unpublished) and NQE.RunMetrics (GET /api/nqe-run-metrics, getNqeQueryRunMetrics, DEBUG_NQE) for forward-skills NQE tuning; route-check at the pins. 2026-10-15: Collectors.Metrics (GET /api/collectors/{collectorName}/metrics, CollectorMetricsController.getCollectorMetrics, DEBUG_COLLECTORS; the DELETE twin is not modelled) for the forward-skills collector-bottleneck check; route-check at the pins. 2026-10-15: ClassicDevices.PatchMany (PATCH /api/networks/{networkId}/classic-devices, patchClassicDevices: one patch for many named devices in one transaction) and ClassicDevices.GetMany (POST ...?action=getBatch, getSpecificClassicDevices) for a large-network bulk migration; route-check at the pins. NQE.RunAll composes NQE.Run into a consistency-checked read of every page. 2026-10-15: ClassicDevices.ConnTypes (GET /api/deviceConnTypes?for=ui, ClientController.getDeviceTypes, @RequiresUser; unpublished) for the forward-skills devices-to-migrate count; SourceTestStatus gains the configured Type, testResult.discoveredType and testResult.controllerInfos; route-check at the pins. 2026-10-16: ControllerManagedSetups.CreateMigratingClassic (POST .../controller-managed-setups?action=migrate, addControllerManagedSetupWithMigration: deletes the classic devices named by the setup's controllers and managed devices and adds the setup in one transaction) and ControllerManagedSetups.Test (?action=test, testControllerManagedSetups, 204 once queued) for an SD-WAN migration; route-check at the pins. 2026-10-16: ControllerManagedSetups.ListWithTestResults (GET .../controller-managed-setups?with=testResult, getControllerManagedSetups: each controller and guest carries its connectivity test result) and setup-level collectorId on ControllerManagedSetup/NewControllerManagedSetup (StoredControllerManagedSetup.collectorId); route-check at the pins. 2026-10-16: DeviceDiscovery -- Start/Stop (POST /api/networks/{networkId}/deviceDiscovery?op=start|stop, DeviceDiscoveryController; collectorId is a query parameter, not a body property), ListDiscovered (GET .../discovered-devices[?since=]) and scheduled discovery ListScheduled/GetScheduled/CreateScheduled/DeleteScheduled (ScheduledDiscoveryController, .../scheduled-discoveries[/{id}]) for an SD-WAN pilot; route-check at the pins. 2026-10-16: ConnectivityTests Start/BulkStart/Stop/BulkStop/List/Get (POST .../connectivityTests/{deviceName}/start|stop, .../bulkStart|bulkStop {devices}, GET .../connectivityTests[/{deviceName}], ClientController) for a failure retest; the whole-network start/stop and ?type=endpoint forms are not wrapped, and a call is capped at 100 devices in the SDK; route-check at the pins. 2026-10-16: CustomCommandGroups List/Get/Create/Update/Delete/Validate (GET/POST .../custom-command-groups[?action=validate], PATCH/DELETE .../{groupName}, CustomCommandGroupController) and ClassicDevices.ResolveGlobs (POST .../classic-devices?action=resolveGlobs, ClassicDeviceController.resolveGlobs: which devices each glob matches) for a custom-command audit; route-check at the pins; 2026-10-17: Predict lifecycle and edit views -- UpdateChangeSet (PATCH .../change-sets/{id}), DuplicateChangeSet/DuplicateChangeSetToNetwork (POST ?action=duplicate[&targetNetworkId=]), GetDraft, DiscardDraftDevice, the version history (ListCommits, GetHeadCommit, GetCommit, RestoreCommit, RestoreCommitAsNew, EditCommitNote, DeleteCommit), whole-config replacement and reads (SaveDeviceConfig PUT .../draft/devices/{d}/config, GetDraftConfig, GetCommittedConfig, PreviewCommandsConfig POST .../config?action=preview) and PAN-OS rule EditSecurityRule/MoveSecurityRule (one PATCH route: definition or predecessor) and DiscardSecurityRuleChange, from ChangeSetController and FirewallPredictController; route-check at the pins.; 2026-10-17: Predict.WithdrawBGPAdvertisement(s) and RestoreBGPAdvertisement(s) (POST .../draft/devices/{d}/bgp-advertisements?action=remove|bulkRemove|restore|bulkRestore, body the key externalPeer/prefix/vrf, ChangeSetController.withdrawAdvertisement[s]/restoreAdvertisement[s], DeviceChanges.addRemovedAdvertisements/withDeletedAdvertisements), correcting the old note that Predict does not model withdrawal: inject/modify are action=add (same key replaces) and withdraw is action=remove, type is the peer type EBGP|IBGP; route-check at the pins; 2026-10-17: Networks.InterestingPaths (GET /api/networks/{networkId}/interesting-path-queries?snapshotId=&type=&maxSeconds=, InterestingPathsController.genInterestingPathQueries: synchronous, VIEW_PATHS, snapshot processed through ADVANCED_REACHABILITY) for the UI's "view interesting paths"; route-check at the pins; 2026-10-17: Predict.GetChangeSetSummary (GET .../change-sets/{id}?view=summary, ChangeSetController.getChangeSetSummary: base info plus linked ServiceNow change requests, MANAGE_CHANGE_SETS and PREDICT_MODELING); route-check at the pins; 2026-10-17: Snapshots.ProcessingQueue (GET /api/snapshot-processing-queue, SnapshotController.getSnapshotProcessingQueue, VIEW_SNAPSHOT_QUEUE: snapshots waiting to be processed, with isReprocessing); route-check at the pins; 2026-10-17: Jobs.DebugView (GET /api/debug/jobs, JobsController.getDebugJobsView, ADMINISTER_SYSTEM: the scheduler's jobs and tasks with status, worker and worker class across orgs; debug surface); route-check at the pins; 2026-10-20: Jobs.CancelForSnapshot (composite: GET /api/jobs/active then DELETE /api/jobs/{cancelLink} for each row of the snapshot; Forward has no snapshot-level cancel route; ADMINISTER_SYSTEM; JobsController, JobService.cancelJobV2, FutureCache.ActiveFuture.cancel) for Skyforge's bounded Predict test timeouts; route-check at the pins; 2026-10-20: Users.Access (GET /api/users/current session roles, then access.go evaluates them against an operation table parsed at run time from a Forward source checkout or a private JSON copy; nothing of Forward's matrix is committed); route-check at the pins; 2026-10-21: Predict.AddChangeSetCheck, UpdateChangeSetCheck, DeleteChangeSetCheck (ChangeSetCheckController POST/PATCH/DELETE .../checks; NewChangeSetCheck, ChangeSetCheckPatch; requested by forward-skills for edit-change-set); route-check at the pins; 2026-10-21: Routing.PrefixSearch, PrefixTrace, PrefixDetails, DevicePrefixInfo (devices/{d}?view=bgp-prefix-info), InstalledPrefixes (PredictController bgp-prefix-search/trace/details and bgp-installed-prefixes (the rp-prefix-* twins exist only on newer builds); requested by forward-skills for the routing read view); route-check at the pins; 2026-10-21: Diffs forwarding-state families -- ARP/MAC/NAT (count via Diffs.Count, ARPDevices/MACDevices/NATDevices, DeviceARP/DeviceMAC/DeviceNAT), L3 routing (L3Devices ?view=devices, L3Prefixes ?view=prefixes, L3Summary, DeviceL3, L3PrefixDetails), vulnerabilities/counts (VulnerabilitiesCounts, VulnerabilitiesBidirectional ?view=bidirectional) and routing-loop/count?view=bidirectional -- DiffController, requested by forward-skills for verify-change impact; route-check at the pins; 2026-10-21: AIAssist.SummarizeFailures (GET /api/diffs/{a}/{b}/failure-summary-assist, PredictAssistController.failureSummaryAssist; AI_ALLOWED and PREDICT_FAILURE_SUMMARY_ASSIST; requested by forward-skills for verify-change ai_summary); route-check at the pins; 2026-10-21: ThreatExposure (definitions list/get/create/update/delete/resolve, analyses evaluate/status/critical-assets summary/direct and transitive exposure details; ThreatExposureController) and EdgeAssets (list, update, delete, SetCriticality/RemoveCriticality via PATCH assets?action=modifyCriticality; EdgeAssetController) for forward-skills' experimental threat-exposure view. These routes are NOT mapped at the pinned builds (only in newer source, behind org properties THREAT_EXPOSURE and EDGE_ASSETS_IN_SOURCES), so each is listed in scripts/routecheck-allow.txt until the pins move; 2026-10-21: Networks.PathsBulk (POST /api/networks/{networkId}/paths-bulk?snapshotId=, published getPathsBulk: many path searches in one request, one result or error object per query in order; the streaming paths-bulk-seq is not wrapped) for the forward-skills reachability matrix; route-check at the pins; 2026-10-22: Jobs.CancelForSnapshot removed (Craig: Forward has no snapshot-level cancel and the SDK does not invent one; the routes stay under Jobs.ListActive and Jobs.Cancel) 2026-10-22: network-level staged link overrides (GET incl. ?view=staged, PUT, PATCH /api/networks/{id}/link-overrides, TopologyController, published spec) added at forward-skills request. 2026-10-22: Forward 26.10 published device interfaces (list, one) and device-diffs (experimental; DeviceController, routecheck at the pins). 2026-10-23: collector remote upgrade (POST /api/collectors/{name}?action=upgrade and POST /api/collectors?action=upgrade, CollectorSetupController, Preview: not in the published spec). 2026-10-24: per-device PATCH of a controller-managed setup controller and guest (ControllerManagedSetupController, published). 2026-10-26: SNMP/performance audit: Performance.Settings/PatchSettings/DefaultThresholds/DevicesWithData/DeviceHealth/DevicesHealth/InterfaceHealth/CollectorDevices/RawSNMPData read from PerformanceController (appserver, not the published spec) and Credentials.UpdateSNMPCredential from CredentialController.patchSnmpCredential. 2026-10-26: Performance.Readiness composes the settings, SNMP credential and classic device reads (no route of its own). 2026-10-27: NetworkMaps (read only) -- List/Get/GetWithDirectory/Snapshot (?view=snapshot)/Structures/Directories from NetworkMapController (appserver, not the published spec), at forward-skills request; the create, edit and delete routes are not wrapped. 2026-10-28: Performance.UploadPayload and UploadPayloadWithIdentity (typed perfpayload.Payload encoded and sent through UploadWithIdentity; no new route). 2026-10-28: Predict gaps -- change-set directories (list, addDir, rename, move, moveChangeSetTo, moveChangeSetsTo, delete with retainChangeSets), bulk change-set delete and tag PATCH, create with dirPath, PrettifyCommands, ExportChangeSetZip, predict-oses and allowed-commands, FirewallObjects (nine FirewallPredictController reads), BGP advertisement diffs (draft and committed, view=diffs), protocol-modeling status and affected-devices (BenchmarkController, internal), and the change-set NQE verification queries; ChangeSetController, FirewallPredictController, BenchmarkController and NqeLibController in newer source at ~/src/fwd, all Preview (not in the published spec); route-check at the pins. 2026-10-28: Licensing.ActivateForOrg (POST /api/orgs/{orgId}/licenses/{licenseId}?action=activate, ForwardSupportLicenseController.activateSaasLicense / activateOnPremLicense: no body for an org with SOFTWARE_CENTRAL off, {fingerprint} for one with it on; @RequiresForwardSupport, SaaS only); route-check at the pins. 2026-10-28: license usage reads -- Licensing.OrgUsage/OrgCloudUsage (GET /api/orgs/{orgId}/platform-usage[?view=vpc], PlatformUsageController, Forward-support login, any supported org), AllOrgUsage (GET /api/admin/platform-usage) and SaaSOrgInfos (GET /api/admin/licenses?view=saas), and for the caller's own org Usage, CCHUsage, CCHUsedSince, CCHHistory, CCHDebug (GET /api/platform-usage?view=cch|cch&days|cch-history|cch-debug), DeviceCounts/LicensedDevices (GET /api/licensed-devices[?view=count]) and UsageHistory (GET /api/metrics/license-usage); appserver controllers, not the published spec, requested by Craig via the customer-deployment and forward-skills sessions; route-check at the pins. 2026-10-28: Integrations.ListTenableSC/CreateTenableSC/UpdateTenableSC/DeleteTenableSC/TestTenableSC (GET .../end-host-scanners filtered to type TENABLE, POST .../tenable-sources[?action=test], PATCH and DELETE .../tenable-sources/{sourceName}; EndHostScannerController, Tenable Security Center, unpublished; mapped at primary 5f7e4ec1841 and stable b1feb6fe1c34), requested by Skyforge. 2026-11-02: Organizations.DeleteNetworkInOrg (DELETE /api/orgs/{orgId}/networks/{networkId}, NetworkController.deleteNetworkForForwardSupport, @RequiresForwardSupport), DeleteOrgNetworks (DELETE /api/orgs/{orgId}/networks, deleteOrgNetworks, internal EDIT_ORG, disabled orgs only) and DeleteOrgCleanly (composite: Admin.ListNetworks GET /api/admin/networks, SetEnabled, DeleteNetworkInOrg per network, then Organizations.Delete); Admin.FDBUsage, FDBSize and PurgeFDBGarbage (GET /api/system/fdb/usage and /size, POST /api/system/fdb/gc, WorkersController, ADMINISTER_SYSTEM); unpublished; requested by Skyforge, at ~/src/fwd fe0daf63c899 and route-check at the pins. 2026-11-02: Predict master-shape audit (~/src/fwd fe0daf63c899): Predict.CommitWithOptions (POST .../commits?note=&analysisMode=, ChangeSetController.commitChangeSet, returns ChangeSetCommitMetadata), Predict.DiscardAllDeviceChanges (POST .../change-sets/{id}/devices/{device}?action=discardChanges, discardAllChanges) and Predict.TriggerProtocolModeling/RetriggerProtocolModeling (POST /internal/snapshots/{id}/protocol-modeling?action=trigger|retrigger, BenchmarkController, MANAGE_PROTOCOL_MODELING); unpublished; route-check at the pins. 2026-11-02: Routing.RPPrefixSearch/RPPrefixTrace/RPPrefixDetails/RPDevicePrefixInfo (POST .../rp-prefix-search|trace|details, GET .../devices/{d}?view=rp-prefix-info, PredictController, master fe0daf63c899: DeviceVrfProtocol router/originatedFrom, RpNodeRef nodeKey+routeSetId, all protocols including IS_IS and OMP); not mapped at the pinned builds, so each is in scripts/routecheck-allow.txt until the pins move. 2026-11-02: ServiceNow change requests for a change set (Integrations.CreateChangeSetChangeRequest, GetChangeSetChangeRequest, AttachToChangeSetChangeRequest, DownloadChangeSetChangeRequestAttachment; ServiceNowController, PREDICT_MODELING + SERVICENOW_CHANGE_REQUESTS, outbound connections), unit packet tests (Predict.RunIEntryChecks, POST /snapshots/{id}/ientrychecks, UNIT_PACKET_TEST; Predict.VerifyPredictModeling, POST /internal/snapshots/{id}/verify-predict-modeling?mode=base, IEntryCheckController) and the protocol-modeling debug reads (Predict.ProtocolSeedRoutes, ProtocolPathSelection, ?view=seed-routes|path-selection, BenchmarkController); master fe0daf63c899, unpublished; route-check at the pins. 2026-11-02: Snapshots.FileExcerpts (GET /api/snapshots/{snapshotId}/files/{device},{file}?lines=a-b, StoredFileController.getStoredFileExcerpts, VIEW_COLLECTED_FILES; answers predictedFileInfo on a predicted snapshot), requested after Skyforge's live phase-0; route-check at the pins. 2026-11-03: org property reads for provenance -- Properties.OrganizationOverrides (GET /api/global-config/{property}?view=overrides, every org's override of one property, Forward support), OrganizationValue (GET /api/orgs/{orgId}/config/{property}), NetworkValue (GET /api/networks/{networkId}/config/{property}) and NetworkOverrides (GET /api/config/{property}/overrides), ConfigController, master fe0daf63c899; DescribeOrganization now also says which layer a value comes from; requested by Skyforge; route-check at the pins. 2026-11-04: SaseSetups (Zscaler SASE setups: list, get, create, patch, delete, test, test connectors, newly discovered) from SaseSetupController at master fe0daf63c899, identical route set at both pins; requested by Skyforge's SASE lane. 2026-11-04: PATCH /api/config/{property}/overrides (Properties.PatchNetworkOverrides) from ConfigController at master, mapped at both pins; found missing in a sync with forward-python-sdk. 2026-11-05: NQE entity decorators (Decorators: list, get, put, delete, managed enable, decorate) from EntityDecoratorController at master fe0daf63c899, same mappings at both pins; requested by forward-skills.; 2026-11-05: Trace.Facets/Trace/Explain onto POST /networks/{id}/trace-facets and /trace (the GUI's flow-trace routes, undocumented, Preview) from TraceController at both pins, captured live on a demo snapshot.; 2026-11-06: ServiceNow incidents (get, close, close many), the seven check-incident routes of CheckController (list, add, add many, link, unlink, refresh, update history), the rest of ServiceNowCmdbController (discovery sources, configuration items, test, get/delete configuration, disable, push, sync history and report, status, payload preview and ZIP), and the partial PATCH of the ServiceNow connection (UpdateServiceNow), from ServiceNowController, CheckController and ServiceNowCmdbController at master fe0daf63c899; 2026-11-07: Forward 26.11 (origin/master cde688bbe7a5, release/26.11.0-01) -- GET /api/networks/{networkId} (Networks.Get) and POST /api/snapshots/{id}?action=reprocess (Snapshots.ReprocessInvalidated), plus includePredicted on the snapshot listing; 2026-11-09: Predict internal debug reads from BenchmarkController at master fe0daf63c899 -- protocol-modeling partitions view and ZIP blob, BGP/OSPF node device lists, BGP node, device OSPF nodes, BGP rules and the change-set subset (rp-nodes).; 2026-11-10: config-nodes device list and per-device config nodes (BenchmarkController at origin/master 340cf5ed97ee, reported by forward-python-sdk).; 2026-11-10: org-level vulnerability scanners (VulnerabilityScannerController, identical on origin/master and release/26.11.0-01): list, create, patch, delete, collect and the test route, plus the network list and include switch. Source-only; nothing run live.; 2026-11-14: org-level HTTP credential store (CredentialController /http-credentials, OrgHttpCredentialService, origin/master), the store the scanner credentialId must come from.; 2026-11-14: Trace.FacetsQuery (the GUI Search page PathQuery) on the existing trace-facets route.; 2026-11-15: Devices.BGPAdvertisements -- GET /api/networks/{networkId}/devices/{deviceName}/bgp-advertisements?vrf=&prefix= (DeviceController.getDeviceBgpAdvertisements), the received-advertisements read for a Predict withdraw pre-check. Predict.VerifyBGPStaging reads the same diffs route and names a withdraw that matched nothing.; 2026-11-15: Predict.BGPCollectionRequirements -- GET /api/networks/{networkId}/bgp-collection-requirements (SyntheticDeviceController), and Predict.BGPAdvertisementReadiness composing it with GET /api/config and the classic-devices list.; 2026-11-15: Checks.Update -- PATCH /api/snapshots/{snapshotId}/checks/{checkId} (CheckController.updateCheck), and Diffs.WaitChecks over the existing check-diff read.; 2026-11-15: NQE.DiffSource diffs two RunAll reads in memory because POST /api/nqe-diffs (NqeController.getNqeQueryDiff) takes only a library queryId.; 2026-11-15: NQE.CheckResult -- POST /api/nqe/queryResults?snapshotId=&resultKey= (NqeController.getNqeQueryResults), the full rows behind an NQE check result key.; 2026-11-15: NQE.BGPSessions and NQE.LLDPAdjacencies send POST /api/nqe through RunAll with the state-preservation queries from Skyforge changedemo/gate/state.go.; 2026-11-15: NQE.InterfaceAdmin, NQE.ACLEntries and NQE.ACLCounts, the interface-admin and ACL state-preservation reads from Skyforge changedemo/gate/state.go, over POST /api/nqe.; 2026-11-15: Predict.BGPAdvertisementReadinessFor reads the same three routes once for several devices; NQE.CheckResult now decodes the internal run result.; 2026-11-15: Trace.TraceFor and Trace.ExplainQuery send the existing trace-facets and trace routes from a TracePathQuery.; 2026-11-15: Integrations.ListInfoblox moved to GET /api/integrations/infoblox (GET .../instances is mapped only with ?view=status, which is the new Integrations.InfobloxStatus).; 2026-11-15: Properties.SetNetwork and ClearNetwork -- PUT/DELETE /api/networks/{networkId}/config/{property} (ConfigController.setNetworkConfigOverride, deleteNetworkConfigOverride), seen live by the AutoCon6 workshop.; 2026-11-15: Diffs.ConnectivityDiffLocationPairs (view=locationPairs&type=, DiffController.getSubnetConnectivityDiffLocationPairs) and its wait.; 2026-11-17: NQERepository.ExportOrgSources and ExportForwardSources -- the bulk source read via POST /api/users/current/nqe/changes?action=export and POST /api/nqe/repos/fwd/commits/head/queries?action=export (NqeLibController), answering a ZIP with a queries-export.proto.; 2026-11-17: typed Predict.List* firewall object reads (address/application/service objects and groups, URL and user objects, zones) over the existing FirewallObjects routes.; 2026-11-17: an optional 'evidence' field on the Predict change-set, predict-oses and ServiceNow change-request rows says where their test fixtures came from: java-source (written from Forward source) or peer-relayed (shape reported by a peer from a live run). No row is recorded-live: the repository holds no recorded response bodies.; 2026-11-17: FwdAppConnection.Test and Proxy and CVEIndex.UpdateFromSoftwareCentral -- the on-prem Software Central connection test, proxy read and CVE index self-update (FwdAppConnectionController: POST /fwd-app-connection?action=test, GET /fwd-app-proxy, POST /cve-index?action=update).; 2026-11-17: ChangeReports.Compare, a composite that lists every route its section reads can send (snapshot listing, the diff families, subnet connectivity, NQE state reads, trace facets, the change set draft and head commit, and the security rules diff).; 2026-11-18: DeviceTags.AddBatchToAt, RemoveBatchFromAt and ListAt, the snapshot-scoped variants (snapshotId query parameter, DeviceTagController).; 2026-11-18: Vulnerabilities.DetectionLogic -- GET /api/cves/{cveId}/detection-logic (VulnerabilityAnalysisController.getCveConfigDetectionLogic, org property CVE_DETECTION_LOGIC_EXPOSED).; 2026-11-18: Properties.CurrentValue -- GET /api/config/{property} (ConfigController.getConfigValue), one effective org property without the whole map.; 2026-11-19: ClassicDevices.ConnTypesExposed (GET /api/deviceConnTypes without for=) and ClassicDevices.CreateWithAPIKey (credential then device) for the Kubernetes CNI types.; 2026-11-19: ControllerManagedSetups.DeleteController and DeleteManagedDevice from ControllerManagedSetupController (mapped at both pins).; 2026-11-19: Properties.EffectiveOrganizationValue (composite of the org value, org CONFIGURED and global CONFIGURED reads).; 2026-11-20: Snapshots.MergeIntoLatest and MergeFileIntoLatest (POST /api/networks/{id}/snapshots?action=merge) from SnapshotController.mergeAndCreateSnapshot at release 26.11.0-10.; 2026-11-23: Meraki cloud-managed setups added (CloudManagedSetups.ListMeraki, GetMeraki, CreateMeraki, PatchMeraki, TestMeraki, DiscoverMeraki, DeleteMeraki; CloudManagedSetupController type=MERAKI mappings at both pins), adding GET and PATCH .../cloud-managed-setups/{setupName} and POST .../cloud-managed-setup-tests; 2026-11-23: EdgeAssets.AddInferredHosts added for Skyforge's parked ask (POST .../inferred-hosts?action=addAsEdgeAsset, DeviceController.addAsEdgeAssets, mapped at both pins 46993a8f8c9 and 6bc6d4fbb06); the route pins moved to those builds; 2026-11-28: the operations of Forward's published 26.11 API (api/apis/*.yaml at the stable pin 6bc6d4fbb06) that no method sent -- encryptors, synthetic-node connections and whole-collection replacements, custom CVE analyses, bulk location and cluster writes, controller-managed bulk writes and connectivity tests, single device tags and tag-to-device changes, single and bulk network endpoints, bulk credential creates, alias deactivation by name or all, the streaming bulk path search and bulk classic-device add and deletes -- added with routes matched to the published path keys and the controllers at that pin; 2026-12-12: the L3 transit network routes (L3TransitNetworkController at the primary pin 46993a8f8c9; not mapped at the stable pin) with their typed methods, SyntheticNodes.ListL3Networks over them or the L3 VPN and intranet reads, and the next label for the network map routes only the primary pin publishes (the dual-build design) 2026-12-23: micro-segmentation setups (Illumio) added from appserver MicroSegmentationSetupController at Forward source f67e2575 (26.12; not mapped at the 26.11 pins): 8 routes, 11 symbols, all preview.; 2026-12-17: the Network Maps writes -- POST/PATCH/DELETE maps, PATCH devices, interface-settings and hidden-links, the link-appearance-rule routes and the map-directory PUT/PATCH/DELETE -- from NetworkMapController and its patch records, mapped at all three pins (46993a8f, 6bc6d4fb, f67e2575) 2026-12-24: DNS zone transfer settings added from appserver DnsSettingsController at Forward source 72043a020107 (26.12): 12 routes, 14 symbols, all preview.; 2026-12-27: secret stores (HashiCorp Vault KV2, OpenBao) -- list, create, enable, patch, delete, test and the per-network test-fetch from SecretStoreController, and credentials whose password or SSH key is a HashiCorpVaultKv2Secret reference, read at fwd 062a33c20ccefc15a93a7340d50b537d8e01af2c (the 26.12.0-10 build); not mapped at the stable pin 6bc6d4fb; 2026-12-29: synthetic-device and WAN circuit backdates send action=backdate beside op=backdate (#39).

Current inventory: **979 semantic call sites**, **685 distinct normalized method+route pairs**, **685 COVERED**, **0 PARTIAL**, **0 MISSING**.

The inventory becomes stale when the consumer adds, removes, or changes a Forward wire call. Run `go run ./cmd/skyforge-coverage -audit /path/to/skyforge/docs/forward-api-sdk-migration-audit.md` to diff the audited route set. The command fails when its audit input is missing.

The API column says how each route's requests stand against Forward's published API, the operations in `api/apis/*.yaml` of the released 26.11 build (`testdata/published_api.txt`). `TestPublishedAPILabels` computes it from every request the tests record for the route's symbols (the wire goldens and the argument table in `published_api_test.go`):

- `published`: every recorded request matches a published operation that is not tagged Experimental.
- `experimental`: every recorded request matches a published operation, and at least one of them is tagged Experimental, which Forward describes as an operation whose contract may change without a deprecation period, that is without notice.
- `next`: the route is not in Forward's published 26.11 files and is in the published files at the primary pin, Forward's unreleased line, which can change it before it ships.
- `preview`: no recorded request matches a published operation. These requests are not in Forward's published 26.11 files: their shape was taken from the appserver's controllers or from consumer usage, and it may change without notice.
- `mixed`: some recorded requests match a published operation and some do not (typically an extra parameter the published operation does not declare). The cell reads `mixed (includes experimental)` when a matching operation is tagged Experimental.
- `unverified`: no request could be recorded for the route, so it was not classified; `testdata/label_unrecorded.txt` gives the reason.

A label covers the requests the tests record, not values they never send: a parameter value no test sends was not checked.

| Method | Normalized route | Typed SDK symbol(s) | Class | API |
|---|---|---|---|---|
| DELETE | `/api/access-control-groups/{groupId}` | `AccessControl.DeleteGroup` | COVERED | preview |
| DELETE | `/api/admin/orgs/{orgId}` | `Organizations.Delete`, `Organizations.DeleteOrgCleanly` | COVERED | preview |
| DELETE | `/api/ai-chats/{chatId}` | `AI.DeleteChat` | COVERED | preview |
| DELETE | `/api/backups/{backupId}` | `Backups.DeleteBackup` | COVERED | preview |
| DELETE | `/api/collectors/{collectorIdOrName}` | `Collectors.Delete` | COVERED | preview |
| DELETE | `/api/config/{property}` | `Properties.ClearCurrent` | COVERED | preview |
| DELETE | `/api/custom-banners/{bannerId}` | `Banners.Delete` | COVERED | preview |
| DELETE | `/api/cve-index` | `CVEIndex.Delete` | COVERED | preview |
| DELETE | `/api/data-files/{dataFileName}` | `DataFiles.Delete` | COVERED | preview |
| DELETE | `/api/decorators/{name}` | `Decorators.Delete` | COVERED | preview |
| DELETE | `/api/device-access-labels/{labelId}` | `AccessControl.DeleteDeviceAccessLabel` | COVERED | preview |
| DELETE | `/api/endpoint-profiles/{profileId}` | `Endpoints.DeleteProfile` | COVERED | published |
| DELETE | `/api/global-config/{property}` | `Properties.ClearGlobal` | COVERED | preview |
| DELETE | `/api/http-credentials/{credentialId}` | `Credentials.DeleteOrgHTTP` | COVERED | preview |
| DELETE | `/api/integrations/dns/groups/{name}` | `DNS.DeleteGroup` | COVERED | preview |
| DELETE | `/api/integrations/infoblox/instances/{instanceId}` | `Integrations.DeleteInfoblox` | COVERED | preview |
| DELETE | `/api/integrations/servicenow` | `Integrations.DeleteServiceNow` | COVERED | preview |
| DELETE | `/api/integrations/servicenow-cmdb/configuration` | `Integrations.DeleteServiceNowCMDBConfiguration` | COVERED | preview |
| DELETE | `/api/jobs/{cancelLink}` | `Jobs.Cancel` | COVERED | preview |
| DELETE | `/api/networks/{networkId}` | `Networks.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/adjacent-networks/{adjacentNetworkName}` | `SyntheticNodes.Delete` | COVERED | next |
| DELETE | `/api/networks/{networkId}/change-set-directories/{dirPath}` | `Predict.DeleteChangeSetDirectory` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/change-sets/{changeSetId}/checks/{checkId}` | `Predict.DeleteChangeSetCheck` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/change-sets/{changeSetId}/commits/{commitId}` | `Predict.DeleteCommit` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/scopes/{scopeId}/rulebases/{rulebaseId}/security-rules/{uuid}` | `Predict.RemoveSecurityRule` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/change-sets/{changeSetId}/draft/devices/{device}` | `Predict.DiscardDraftDevice` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/change-sets/{id}` | `Predict.DeleteChangeSet` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/classic-devices/{deviceName}` | `ClassicDevices.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/cli-credentials/{credentialId}` | `Credentials.DeleteCLI` | COVERED | published |
| DELETE | `/api/networks/{networkId}/cloud-managed-setups/{setupName}` | `CloudManagedSetups.DeleteMist`, `CloudManagedSetups.DeleteMeraki` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/cloudAccounts/{accountName}` | `CloudAccounts.Delete` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/collection-schedules/{scheduleId}` | `CollectionSchedules.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/config/{property}` | `Properties.ClearNetwork` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/controller-managed-setups/{setupName}` | `ControllerManagedSetups.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/controller-managed-setups/{setupName}/controllers/{name}` | `ControllerManagedSetups.DeleteController` | COVERED | published |
| DELETE | `/api/networks/{networkId}/controller-managed-setups/{setupName}/managed-devices/{name}` | `ControllerManagedSetups.DeleteManagedDevice` | COVERED | published |
| DELETE | `/api/networks/{networkId}/custom-command-groups/{groupName}` | `CustomCommandGroups.Delete` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/data-connectors/{name}` | `DataConnectors.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/data-files/{dataFileName}` | `DataFiles.RemoveFromNetwork` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/device-tags/{tagName}` | `DeviceTags.DeleteTag` | COVERED | published |
| DELETE | `/api/networks/{networkId}/edge-assets/{assetName}` | `EdgeAssets.Delete` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/encryptors/{deviceName}` | `SyntheticNodes.DeleteEncryptor` | COVERED | published |
| DELETE | `/api/networks/{networkId}/endpoints/{name}` | `Endpoints.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/http-credentials/{credentialId}` | `Credentials.DeleteHTTP` | COVERED | published |
| DELETE | `/api/networks/{networkId}/internet-node/connections` | `SyntheticNodes.DeleteConnections`, `SyntheticNodes.DeleteAllConnections` | COVERED | published |
| DELETE | `/api/networks/{networkId}/intranet-nodes/{nodeName}` | `SyntheticNodes.DeleteIntranetNode`, `SyntheticNodes.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/intranet-nodes/{nodeName}/connections` | `SyntheticNodes.DeleteConnections`, `SyntheticNodes.DeleteAllConnections` | COVERED | published |
| DELETE | `/api/networks/{networkId}/jumpServers/{jumpServerId}` | `JumpServers.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/l2-vpns/{l2VpnName}` | `SyntheticNodes.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/l2-vpns/{l2VpnName}/connections` | `SyntheticNodes.DeleteL2Connections`, `SyntheticNodes.DeleteAllL2Connections` | COVERED | published |
| DELETE | `/api/networks/{networkId}/l3-transit-networks/{name}` | `SyntheticNodes.DeleteL3TransitNetwork` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/l3-transit-networks/{name}/connections` | `SyntheticNodes.DeleteL3TransitConnections` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/l3-vpns/{l3VpnName}` | `SyntheticNodes.DeleteL3VPN`, `SyntheticNodes.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/l3-vpns/{l3VpnName}/connections` | `SyntheticNodes.DeleteConnections`, `SyntheticNodes.DeleteAllConnections` | COVERED | published |
| DELETE | `/api/networks/{networkId}/locations/{locationId}` | `Locations.Delete` | COVERED | published |
| DELETE | `/api/networks/{networkId}/locations/{locationId}/clusters/{clusterName}` | `Locations.DeleteCluster` | COVERED | published |
| DELETE | `/api/networks/{networkId}/map-directories/{directory}` | `NetworkMaps.DeleteDirectory` | COVERED | next |
| DELETE | `/api/networks/{networkId}/maps/{mapId}` | `NetworkMaps.Delete` | COVERED | next |
| DELETE | `/api/networks/{networkId}/maps/{mapId}/link-appearance-rules/{ruleId}` | `NetworkMaps.DeleteLinkAppearanceRule` | COVERED | next |
| DELETE | `/api/networks/{networkId}/micro-segmentation-setups/{setupName}` | `MicroSegmentation.Delete` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/rapid7-sources/{sourceName}` | `Integrations.DeleteRapid7` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/sase-setups/{name}` | `SaseSetups.Delete` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/scheduled-discoveries/{scheduledDiscoveryId}` | `DeviceDiscovery.DeleteScheduled` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/snmpCredentials/{credentialId}` | `Credentials.DeleteSNMP` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/tenable-sources/{sourceName}` | `Integrations.DeleteTenableSC` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/threat-exposure-definitions/{definitionId}` | `ThreatExposure.DeleteDefinition` | COVERED | preview |
| DELETE | `/api/networks/{networkId}/vulnerabilities/{cveId}/analyses/{os}` | `Vulnerabilities.DeleteAnalysis` | COVERED | published |
| DELETE | `/api/networks/{networkId}/wan-circuits/{wanCircuitName}` | `WanCircuits.Delete` | COVERED | published |
| DELETE | `/api/orgs/{orgId}/config/software_central` | `Properties.ClearOrganization` | COVERED | preview |
| DELETE | `/api/orgs/{orgId}/licenses` | `Licensing.RemoveAllForOrg` | COVERED | preview |
| DELETE | `/api/orgs/{orgId}/networks` | `Organizations.DeleteOrgNetworks`, `Organizations.DeleteOrgCleanly` | COVERED | preview |
| DELETE | `/api/orgs/{orgId}/networks/{networkId}` | `Organizations.DeleteNetworkInOrg`, `Organizations.DeleteOrgCleanly` | COVERED | preview |
| DELETE | `/api/secret-stores/{secretStoreId}` | `SecretStores.Delete` | COVERED | preview |
| DELETE | `/api/snapshots/{snapshotId}` | `Snapshots.Delete` | COVERED | published |
| DELETE | `/api/snapshots/{snapshotId}/aliases` | `Aliases.DeactivateMany`, `Aliases.DeactivateAll` | COVERED | published |
| DELETE | `/api/snapshots/{snapshotId}/aliases/{name}` | `Aliases.Deactivate` | COVERED | published |
| DELETE | `/api/snapshots/{snapshotId}/checks` | `Checks.DeactivateAll` | COVERED | published |
| DELETE | `/api/snapshots/{snapshotId}/checks/{checkId}` | `Checks.Deactivate` | COVERED | published |
| DELETE | `/api/trusted-certificates/{name}` | `TrustedCertificates.Delete` | COVERED | preview |
| DELETE | `/api/tsig-credentials/{credentialId}` | `DNS.DeleteTSIGCredential` | COVERED | preview |
| DELETE | `/api/users/current/nqe/changes` | `NQERepository.DiscardChange` | COVERED | preview |
| DELETE | `/api/users/current/tokens/{tokenName}` | `Users.DeleteToken` | COVERED | preview |
| DELETE | `/api/users/{userId}` | `Admin.DeleteUser`, `Users.Delete` | COVERED | published |
| DELETE | `/api/users/{userId}/2fa` | `Users.Reset2FA` | COVERED | preview |
| DELETE | `/api/users/{userId}/roles/network/{networkId}` | `Users.ClearNetworkRoles` | COVERED | preview |
| DELETE | `/api/users/{userId}/roles/network/{networkId}/{role}` | `Users.RemoveNetworkRole` | COVERED | preview |
| DELETE | `/api/users/{userId}/roles/org/ADMIN` | `Users.RevokeOrgAdmin` | COVERED | preview |
| DELETE | `/api/users/{userId}/tokens/{tokenName}` | `Users.DeleteTokenFor` | COVERED | preview |
| DELETE | `/api/vulnerability-scanners/{name}` | `Integrations.DeleteVulnerabilityScanner` | COVERED | preview |
| DELETE | `/api/webhooks/{webhookName}` | `Webhooks.Delete` | COVERED | preview |
| GET | `/api/access-control-groups` | `AccessControl.ListGroups`, `AccessControl.GroupNames` | COVERED | preview |
| GET | `/api/admin/impersonate` | `Browser.Impersonate`, `Browser.ImpersonateWithServiceCredential` | COVERED | preview |
| GET | `/api/admin/licenses` | `Licensing.SaaSOrgInfos` | COVERED | preview |
| GET | `/api/admin/networks` | `Admin.ListNetworks`, `Organizations.DeleteOrgCleanly` | COVERED | preview |
| GET | `/api/admin/orgs` | `Organizations.List` | COVERED | preview |
| GET | `/api/admin/platform-usage` | `Licensing.AllOrgUsage` | COVERED | preview |
| GET | `/api/admin/users` | `Admin.ListUsers`, `Organizations.DeleteOrgCleanly` | COVERED | preview |
| GET | `/api/admin/users/{idOrUsername}` | `Admin.LookupUser` | COVERED | preview |
| GET | `/api/ai-chats` | `AI.ListChats` | COVERED | preview |
| GET | `/api/ai-chats/{chatId}` | `AI.GetChat`, `AI.StartChatOperation` | COVERED | preview |
| GET | `/api/ai-chats/{chatId}/messages` | `AI.ListMessages` | COVERED | preview |
| GET | `/api/approved-cli-commands` | `Endpoints.ApprovedCLICommands` | COVERED | preview |
| GET | `/api/audit-logs` | `AuditLogs.List` | COVERED | preview |
| GET | `/api/auth/saml-settings` | `SAML.GetSettings` | COVERED | preview |
| GET | `/api/backup-settings` | `Backups.GetSettings` | COVERED | preview |
| GET | `/api/backup-settings/storage` | `Backups.GetS3Storage` | COVERED | preview |
| GET | `/api/backups` | `Backups.Last`, `Backups.ListBackups`, `Backups.BackupProgress`, `Backups.LastRestoreResult` | COVERED | preview |
| GET | `/api/collection-settings` | `Collectors.GetOrganizationSettings` | COVERED | preview |
| GET | `/api/collector-tasks` | `CollectorTasks.List`, `CollectorTasks.Progress`, `CollectorTasks.SnapshotProgress` | COVERED | mixed |
| GET | `/api/collector-tasks/{taskId}` | `CollectorTasks.Get`, `CollectorTasks.StartOperation`, `Snapshots.Collect`, `TrustedCertificates.ApplyOperations`, `CollectorTasks.SubTasksAt`, `CollectorTasks.GetWithSubTasks` | COVERED | mixed |
| GET | `/api/collector/exceptions` | `Snapshots.CollectionExceptions` | COVERED | preview |
| GET | `/api/collectors` | `Collectors.List` | COVERED | preview |
| GET | `/api/collectors/{collectorId}/collection-settings` | `Collectors.GetSettings` | COVERED | preview |
| GET | `/api/collectors/{collectorName}/metrics` | `Collectors.Metrics` | COVERED | preview |
| GET | `/api/config` | `Properties.Current`, `Predict.BGPAdvertisementReadiness`, `Predict.BGPAdvertisementReadinessFor` | COVERED | preview |
| GET | `/api/config/{property}` | `Properties.CurrentValue` | COVERED | preview |
| GET | `/api/config/{property}/overrides` | `Properties.NetworkOverrides` | COVERED | preview |
| GET | `/api/critical-states` | `Banners.CriticalStates` | COVERED | preview |
| GET | `/api/custom-banners` | `Banners.List` | COVERED | preview |
| GET | `/api/cve-index` | `CVEIndex.Download`, `CVEIndex.Metadata` | COVERED | mixed |
| GET | `/api/cves/{cveId}/detection-logic` | `Vulnerabilities.DetectionLogic` | COVERED | preview |
| GET | `/api/data-files` | `DataFiles.List` | COVERED | preview |
| GET | `/api/data-files/{dataFileName}` | `DataFiles.Content` | COVERED | preview |
| GET | `/api/data-files/{dataFileName}/schema` | `DataFiles.Schema` | COVERED | preview |
| GET | `/api/debug/jobs` | `Jobs.DebugView` | COVERED | preview |
| GET | `/api/decorators` | `Decorators.List`, `Decorators.Get` | COVERED | preview |
| GET | `/api/default-performance-thresholds` | `Performance.DefaultThresholds` | COVERED | preview |
| GET | `/api/deployment-artifacts` | `SoftwareCentral.ListDeploymentArtifacts`, `SoftwareCentral.ListForwardApplianceOVAs` | COVERED | preview |
| GET | `/api/deployment-artifacts/{artifactId}` | `SoftwareCentral.DeploymentArtifactURL`, `SoftwareCentral.DownloadDeploymentArtifact` | COVERED | preview |
| GET | `/api/deployment-config/{property}` | `Configuration.GetDeployment` | COVERED | preview |
| GET | `/api/device-access-labels` | `AccessControl.ListDeviceAccessLabels`, `AccessControl.DeviceAccessLabelNames` | COVERED | preview |
| GET | `/api/deviceConnTypes` | `ClassicDevices.ConnTypes`, `ClassicDevices.ConnTypesExposed` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/acl` | `Diffs.ACLDevices`, `Diffs.Count`, `Diffs.MaterialSummary`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/acl/devices/{deviceName}` | `Diffs.DeviceACL` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/arp` | `Diffs.ARPDevices` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/arp/devices/{deviceName}` | `Diffs.DeviceARP` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/checks` | `Diffs.Checks`, `Diffs.WaitChecks`, `Diffs.ChecksCount`, `Diffs.MaterialSummary`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/cloud-acl` | `Diffs.Count`, `Diffs.MaterialSummary`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/cloud-objects` | `Diffs.Count`, `Diffs.MaterialSummary`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/devices` | `Diffs.Count`, `Diffs.Devices`, `Diffs.MaterialSummary`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/failure-summary-assist` | `AIAssist.SummarizeFailures` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/files` | `Diffs.FilesCount`, `Diffs.MaterialSummary`, `Diffs.Files`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/interfaces` | `Diffs.Count`, `Diffs.MaterialSummary`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/l2` | `Diffs.Count`, `Diffs.MaterialSummary`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/l3` | `Diffs.L3Devices`, `Diffs.L3Prefixes`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/l3/devices/{deviceName}` | `Diffs.DeviceL3` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/l3/prefixes/{prefix}` | `Diffs.L3PrefixDetails` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/l3/summary` | `Diffs.L3Summary` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/mac` | `Diffs.MACDevices` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/mac/devices/{deviceName}` | `Diffs.DeviceMAC` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/nat` | `Diffs.NATDevices` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/nat/devices/{deviceName}` | `Diffs.DeviceNAT` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/routing-loop/count` | `Diffs.Count`, `Diffs.MaterialSummary`, `Diffs.RoutingLoopsBidirectional`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/subnet-connectivity` | `Diffs.ConnectivityDiffLocationPair`, `Diffs.ConnectivityDiffLocationPairs`, `Diffs.ConnectivityDiffLocations`, `Diffs.SubnetConnectivity`, `Diffs.WaitConnectivityDiffLocationPairs`, `Diffs.WaitForSubnetConnectivity`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/topology` | `Diffs.Count`, `Diffs.MaterialSummary`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/diffs/{snapshotAId}/{snapshotBId}/vulnerabilities/counts` | `Diffs.VulnerabilitiesCounts`, `Diffs.VulnerabilitiesBidirectional`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/endpoint-profiles` | `Endpoints.ListProfiles` | COVERED | mixed |
| GET | `/api/endpoint-profiles/{profileId}` | `Endpoints.GetProfile` | COVERED | published |
| GET | `/api/fwd-app-proxy` | `FwdAppConnection.Proxy` | COVERED | preview |
| GET | `/api/global-config` | `Properties.Global`, `Properties.EffectiveOrganizationValue`, `Properties.DescribeOrganization` | COVERED | preview |
| GET | `/api/global-config/{property}` | `Properties.OrganizationOverrides` | COVERED | preview |
| GET | `/api/http-credentials` | `Credentials.ListOrgHTTP` | COVERED | preview |
| GET | `/api/http-credentials/{credentialId}` | `Credentials.GetOrgHTTP` | COVERED | preview |
| GET | `/api/integrations/dns` | `DNS.Configuration` | COVERED | preview |
| GET | `/api/integrations/dns/groups` | `DNS.ListGroups`, `DNS.ListGroupsWithResults` | COVERED | preview |
| GET | `/api/integrations/dns/groups/{name}` | `DNS.GetGroup` | COVERED | preview |
| GET | `/api/integrations/infoblox` | `Integrations.ListInfoblox`, `Integrations.ListInfobloxLegacy` | COVERED | preview |
| GET | `/api/integrations/infoblox/instances` | `Integrations.InfobloxStatus` | COVERED | preview |
| GET | `/api/integrations/servicenow` | `Integrations.GetServiceNow` | COVERED | preview |
| GET | `/api/integrations/servicenow-cmdb` | `Integrations.ServiceNowCMDBPayload`, `Integrations.DownloadServiceNowCMDBPayload` | COVERED | preview |
| GET | `/api/integrations/servicenow-cmdb/configuration` | `Integrations.GetServiceNowCMDBConfiguration` | COVERED | preview |
| GET | `/api/integrations/servicenow-cmdb/status` | `Integrations.ServiceNowCMDBStatusReport` | COVERED | preview |
| GET | `/api/integrations/servicenow-cmdb/synchronization-history` | `Integrations.ServiceNowCMDBSyncHistory` | COVERED | preview |
| GET | `/api/integrations/servicenow-cmdb/synchronization-report` | `Integrations.DownloadServiceNowCMDBSyncReport` | COVERED | preview |
| GET | `/api/integrations/servicenow/incidents/{incidentNumber}` | `Integrations.GetServiceNowIncident` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/bgp-nodes` | `Predict.BGPNodeDevices` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/bgp-rules` | `Predict.BGPRules` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/config-nodes` | `Predict.ConfigNodeDevices` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/devices/{deviceName}/config-nodes` | `Predict.ConfigNodes` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/devices/{deviceName}/ospf-nodes` | `Predict.OSPFNodes` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/devices/{deviceName}/vrfs/{vrfName}/bgp-node` | `Predict.BGPNode` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/ospf-nodes` | `Predict.OSPFNodeDevices` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/protocol-modeling` | `Predict.ProtocolModelingDone`, `Predict.AffectedDevices`, `Predict.ProtocolSeedRoutes`, `Predict.ProtocolPathSelection`, `Predict.ProtocolModelingPartitions`, `Predict.DownloadProtocolModeling` | COVERED | preview |
| GET | `/api/internal/snapshots/{snapshotId}/rp-nodes` | `Predict.ChangeSetSubset` | COVERED | preview |
| GET | `/api/jobs/active` | `Jobs.ListActive` | COVERED | preview |
| GET | `/api/jobs/completed` | `Jobs.ListCompleted` | COVERED | preview |
| GET | `/api/l7-applications` | `Networks.L7Applications` | COVERED | published |
| GET | `/api/licensed-devices` | `Licensing.DeviceCounts`, `Licensing.LicensedDevices` | COVERED | preview |
| GET | `/api/licensed-edge-assets` | `Licensing.EdgeAssetCounts` | COVERED | preview |
| GET | `/api/licenses` | `Licensing.List`, `Licensing.TierAndStatus` | COVERED | preview |
| GET | `/api/metrics/license-usage` | `Licensing.UsageHistory` | COVERED | preview |
| GET | `/api/networks` | `Networks.List`, `Networks.CheckAccess`, `Networks.Get` | COVERED | published |
| GET | `/api/networks/{networkId}` | `Networks.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/adjacent-networks` | `SyntheticNodes.List` | COVERED | next |
| GET | `/api/networks/{networkId}/adjacent-networks/{adjacentNetworkName}` | `SyntheticNodes.Get` | COVERED | next |
| GET | `/api/networks/{networkId}/atlas` | `Locations.Atlas`, `Locations.AtlasByLocation` | COVERED | mixed |
| GET | `/api/networks/{networkId}/aws-cap-credentials/{credentialId}` | `CloudAccounts.GetAWSCapCredential` | COVERED | preview |
| GET | `/api/networks/{networkId}/bgp-collection-requirements` | `Predict.BGPAdvertisementReadiness`, `Predict.BGPAdvertisementReadinessFor`, `Predict.BGPCollectionRequirements` | COVERED | preview |
| GET | `/api/networks/{networkId}/bgp-installed-prefixes` | `Routing.InstalledPrefixes` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-set-directories` | `Predict.ListChangeSetDirectories` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets` | `Predict.ListChangeSets` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}` | `Predict.GetChangeSetSummary`, `Predict.ExportChangeSetZip` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/checks` | `Predict.ListChangeSetChecks` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/commits` | `Predict.ListCommits` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/commits/head` | `Predict.GetHeadCommit`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/commits/{commitId}` | `Predict.GetCommit` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/commits/{commitId}/devices/{device}/bgp-advertisements` | `Predict.CommittedBGPAdvertisementDiffs` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/commits/{commitId}/devices/{device}/config` | `Predict.GetCommittedConfig` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/address-groups` | `Predict.FirewallObjects`, `Predict.ListAddressGroups` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/address-objects` | `Predict.FirewallObjects`, `Predict.ListAddressObjects` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/application-groups` | `Predict.FirewallObjects`, `Predict.ListApplicationGroups` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/application-objects` | `Predict.FirewallObjects`, `Predict.ListApplicationObjects` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/security-rules-diff` | `Predict.SecurityRulesDiff`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/service-groups` | `Predict.FirewallObjects`, `Predict.ListServiceGroups` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/service-objects` | `Predict.FirewallObjects`, `Predict.ListServiceObjects` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/url-objects` | `Predict.FirewallObjects`, `Predict.ListURLObjects` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/user-objects` | `Predict.FirewallObjects`, `Predict.ListUserObjects` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/zones` | `Predict.FirewallObjects`, `Predict.ListFirewallZones` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/draft` | `Predict.GetDraft`, `ChangeReports.Compare` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/draft/devices/{device}/bgp-advertisements` | `Predict.BGPAdvertisementDiffs`, `Predict.VerifyBGPStaging` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/draft/devices/{device}/config` | `Predict.GetDraftConfig` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/predicted-snapshots` | `Predict.ListPredictedSnapshots` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/servicenow/change-requests/{sysId}` | `Integrations.GetChangeSetChangeRequest` | COVERED | preview |
| GET | `/api/networks/{networkId}/change-sets/{changeSetId}/servicenow/change-requests/{sysId}/attachments/{fileSysId}` | `Integrations.DownloadChangeSetChangeRequestAttachment` | COVERED | preview |
| GET | `/api/networks/{networkId}/classic-devices` | `ClassicDevices.List`, `ClassicDevices.ListTestStatuses`, `Performance.Readiness`, `Predict.BGPAdvertisementReadiness`, `Predict.BGPAdvertisementReadinessFor` | COVERED | mixed |
| GET | `/api/networks/{networkId}/classic-devices/{deviceName}` | `ClassicDevices.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/cli-credentials` | `Credentials.ListCLI` | COVERED | published |
| GET | `/api/networks/{networkId}/cli-credentials/{credentialId}` | `Credentials.GetCLI` | COVERED | published |
| GET | `/api/networks/{networkId}/cloud-managed-setups` | `CloudManagedSetups.ListMist`, `CloudManagedSetups.ListMeraki` | COVERED | preview |
| GET | `/api/networks/{networkId}/cloud-managed-setups/{setupName}` | `CloudManagedSetups.GetMeraki` | COVERED | preview |
| GET | `/api/networks/{networkId}/cloud-objects` | `Networks.CloudObjects` | COVERED | preview |
| GET | `/api/networks/{networkId}/cloud-objects/{objectId}` | `Networks.CloudObject` | COVERED | preview |
| GET | `/api/networks/{networkId}/cloud-objects/{objectId}/files` | `Networks.CloudObjectFiles` | COVERED | preview |
| GET | `/api/networks/{networkId}/cloudAccounts` | `CloudAccounts.List`, `CloudAccounts.Get`, `CloudAccounts.NewlyDiscovered` | COVERED | preview |
| GET | `/api/networks/{networkId}/cloudAccounts/aws/assumeRole/externalId` | `CloudAccounts.AWSAssumeRoleExternalID` | COVERED | preview |
| GET | `/api/networks/{networkId}/collection-metrics` | `Snapshots.CollectionMetrics` | COVERED | preview |
| GET | `/api/networks/{networkId}/collection-schedules` | `CollectionSchedules.List` | COVERED | published |
| GET | `/api/networks/{networkId}/collection-schedules/{scheduleId}` | `CollectionSchedules.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/collector` | `Collectors.Attachment` | COVERED | preview |
| GET | `/api/networks/{networkId}/config/{property}` | `Properties.NetworkValue` | COVERED | preview |
| GET | `/api/networks/{networkId}/connectivityTests` | `ConnectivityTests.List` | COVERED | preview |
| GET | `/api/networks/{networkId}/connectivityTests/{deviceName}` | `ConnectivityTests.Get` | COVERED | preview |
| GET | `/api/networks/{networkId}/controller-managed-setups` | `ControllerManagedSetups.List`, `ControllerManagedSetups.ListWithTestResults` | COVERED | published |
| GET | `/api/networks/{networkId}/custom-command-groups` | `CustomCommandGroups.List`, `CustomCommandGroups.Get` | COVERED | preview |
| GET | `/api/networks/{networkId}/dashboards` | `Dashboards.List`, `Dashboards.Defaults` | COVERED | preview |
| GET | `/api/networks/{networkId}/dashboards/{dashboardId}` | `Dashboards.Get` | COVERED | preview |
| GET | `/api/networks/{networkId}/dashboards/{dashboardId}/display-settings` | `Dashboards.DisplaySettings` | COVERED | preview |
| GET | `/api/networks/{networkId}/data-connectors` | `DataConnectors.List` | COVERED | published |
| GET | `/api/networks/{networkId}/data-connectors/{name}` | `DataConnectors.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/data-files` | `DataFiles.ListForNetwork` | COVERED | preview |
| GET | `/api/networks/{networkId}/device-diffs/{before}/{after}` | `Devices.Diff` | COVERED | experimental |
| GET | `/api/networks/{networkId}/device-metrics` | `Performance.DeviceMetrics`, `Performance.DeviceMetricsDocument` | COVERED | preview |
| GET | `/api/networks/{networkId}/device-statuses` | `Collections.DeviceStatuses` | COVERED | preview |
| GET | `/api/networks/{networkId}/device-tags` | `DeviceTags.List`, `DeviceTags.ListAt` | COVERED | published |
| GET | `/api/networks/{networkId}/device-tags/{tagName}` | `DeviceTags.GetTag`, `DeviceTags.GetTagWithDevices` | COVERED | published |
| GET | `/api/networks/{networkId}/device-vulnerabilities` | `Vulnerabilities.ListDevices` | COVERED | preview |
| GET | `/api/networks/{networkId}/devices` | `Devices.List` | COVERED | mixed |
| GET | `/api/networks/{networkId}/devices/{deviceIdOrName}` | `Devices.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/devices/{deviceIdOrName}/files` | `Devices.ListFiles` | COVERED | published |
| GET | `/api/networks/{networkId}/devices/{deviceName}` | `Routing.DevicePrefixInfo`, `Routing.RPDevicePrefixInfo` | COVERED | preview |
| GET | `/api/networks/{networkId}/devices/{deviceName}/bgp-advertisements` | `Devices.BGPAdvertisements` | COVERED | preview |
| GET | `/api/networks/{networkId}/devices/{deviceName}/files/{fileName}` | `Devices.DownloadFile`, `Devices.DownloadFileHead` | COVERED | published |
| GET | `/api/networks/{networkId}/devices/{deviceName}/health` | `Performance.DeviceHealth` | COVERED | preview |
| GET | `/api/networks/{networkId}/devices/{deviceName}/interfaces` | `Devices.Interfaces` | COVERED | experimental |
| GET | `/api/networks/{networkId}/devices/{deviceName}/interfaces/{interfaceName}` | `Devices.Interface` | COVERED | experimental |
| GET | `/api/networks/{networkId}/devices/{deviceName}/interfaces/{interfaceName}/health` | `Performance.InterfaceHealth` | COVERED | preview |
| GET | `/api/networks/{networkId}/discovered-devices` | `DeviceDiscovery.ListDiscovered` | COVERED | preview |
| GET | `/api/networks/{networkId}/edge-assets` | `EdgeAssets.List` | COVERED | preview |
| GET | `/api/networks/{networkId}/encryptors` | `SyntheticNodes.ListEncryptors` | COVERED | published |
| GET | `/api/networks/{networkId}/encryptors/{deviceName}` | `SyntheticNodes.GetEncryptor` | COVERED | published |
| GET | `/api/networks/{networkId}/end-host-scanners` | `Integrations.ListRapid7`, `Integrations.ListTenableSC` | COVERED | preview |
| GET | `/api/networks/{networkId}/endpoints` | `Endpoints.List`, `Endpoints.ListTestStatuses` | COVERED | published |
| GET | `/api/networks/{networkId}/endpoints/{endpointName}` | `Endpoints.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/http-credentials` | `Credentials.ListHTTP` | COVERED | published |
| GET | `/api/networks/{networkId}/http-credentials/{credentialId}` | `Credentials.GetHTTP` | COVERED | published |
| GET | `/api/networks/{networkId}/interesting-path-queries` | `Networks.InterestingPaths` | COVERED | preview |
| GET | `/api/networks/{networkId}/interface-metrics` | `Performance.InterfaceMetrics`, `Performance.InterfaceMetricsDocument` | COVERED | preview |
| GET | `/api/networks/{networkId}/internet-node` | `SyntheticNodes.GetInternetNode`, `SyntheticNodes.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/internet-node/connection-suggestions` | `SyntheticNodes.InternetConnectionSuggestions` | COVERED | preview |
| GET | `/api/networks/{networkId}/internet-node/connections` | `SyntheticNodes.Connections` | COVERED | published |
| GET | `/api/networks/{networkId}/intranet-nodes` | `SyntheticNodes.ListIntranetNodes`, `SyntheticNodes.List`, `SyntheticNodes.ListL3Networks` | COVERED | published |
| GET | `/api/networks/{networkId}/intranet-nodes/{nodeName}` | `SyntheticNodes.GetIntranetNode`, `SyntheticNodes.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/intranet-nodes/{nodeName}/connections` | `SyntheticNodes.Connections` | COVERED | published |
| GET | `/api/networks/{networkId}/jumpServers` | `JumpServers.List` | COVERED | published |
| GET | `/api/networks/{networkId}/kpi-categories` | `Scorecards.KPICategories`, `Scorecards.KPICategoryDefinitions` | COVERED | preview |
| GET | `/api/networks/{networkId}/l2-vpns` | `SyntheticNodes.List` | COVERED | published |
| GET | `/api/networks/{networkId}/l2-vpns/{l2VpnName}` | `SyntheticNodes.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/l2-vpns/{l2VpnName}/connections` | `SyntheticNodes.L2Connections` | COVERED | published |
| GET | `/api/networks/{networkId}/l3-transit-networks` | `SyntheticNodes.ListL3TransitNetworks`, `SyntheticNodes.ListL3Networks` | COVERED | preview |
| GET | `/api/networks/{networkId}/l3-transit-networks/{name}` | `SyntheticNodes.GetL3TransitNetwork` | COVERED | preview |
| GET | `/api/networks/{networkId}/l3-transit-networks/{name}/connections` | `SyntheticNodes.L3TransitConnections` | COVERED | preview |
| GET | `/api/networks/{networkId}/l3-vpns` | `SyntheticNodes.ListL3VPNs`, `SyntheticNodes.List`, `SyntheticNodes.ListL3Networks` | COVERED | published |
| GET | `/api/networks/{networkId}/l3-vpns/{l3VpnName}` | `SyntheticNodes.GetL3VPN`, `SyntheticNodes.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/l3-vpns/{l3VpnName}/connections` | `SyntheticNodes.Connections` | COVERED | published |
| GET | `/api/networks/{networkId}/link-overrides` | `Topology.NetworkOverrides`, `Topology.SnapshotOverrides`, `Topology.StagedOverrideChanges` | COVERED | published |
| GET | `/api/networks/{networkId}/locations` | `Locations.List` | COVERED | published |
| GET | `/api/networks/{networkId}/locations/{locationId}` | `Locations.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/locations/{locationId}/clusters` | `Locations.ListClusters` | COVERED | published |
| GET | `/api/networks/{networkId}/locations/{locationId}/clusters/{clusterName}` | `Locations.GetCluster` | COVERED | published |
| GET | `/api/networks/{networkId}/map-directories` | `NetworkMaps.Directories` | COVERED | next |
| GET | `/api/networks/{networkId}/maps` | `NetworkMaps.List` | COVERED | next |
| GET | `/api/networks/{networkId}/maps/{mapId}` | `NetworkMaps.Get`, `NetworkMaps.GetWithDirectory`, `NetworkMaps.Snapshot` | COVERED | next |
| GET | `/api/networks/{networkId}/maps/{mapId}/link-appearance-rules` | `NetworkMaps.LinkAppearanceRules` | COVERED | next |
| GET | `/api/networks/{networkId}/maps/{mapId}/link-appearance-rules/{ruleId}` | `NetworkMaps.LinkAppearanceRule` | COVERED | next |
| GET | `/api/networks/{networkId}/maps/{mapId}/structures` | `NetworkMaps.Structures` | COVERED | preview |
| GET | `/api/networks/{networkId}/micro-segmentation-setups` | `MicroSegmentation.List` | COVERED | preview |
| GET | `/api/networks/{networkId}/micro-segmentation-setups/{setupName}` | `MicroSegmentation.Get`, `MicroSegmentation.DiscoveryStatus` | COVERED | preview |
| GET | `/api/networks/{networkId}/micro-segmentation-setups/{setupName}/discovered-workloads` | `MicroSegmentation.DiscoveredWorkloads` | COVERED | preview |
| GET | `/api/networks/{networkId}/missing-devices` | `Devices.Missing` | COVERED | published |
| GET | `/api/networks/{networkId}/nqe-executions/{executionKey}` | `NQE.StartOperation`, `NQE.Status` | COVERED | published |
| GET | `/api/networks/{networkId}/nqe-executions/{executionKey}/result` | `NQE.Result`, `NQE.ResultJSONLines` | COVERED | published |
| GET | `/api/networks/{networkId}/paths` | `Networks.Paths` | COVERED | published |
| GET | `/api/networks/{networkId}/performance/devices` | `Performance.CollectorDevices` | COVERED | preview |
| GET | `/api/networks/{networkId}/performance/devices-with-data` | `Performance.DevicesWithData` | COVERED | preview |
| GET | `/api/networks/{networkId}/performance/raw-data` | `Performance.RawSNMPData` | COVERED | preview |
| GET | `/api/networks/{networkId}/performance/settings` | `Performance.Settings`, `Performance.Readiness` | COVERED | preview |
| GET | `/api/networks/{networkId}/proxies` | `Proxies.List` | COVERED | preview |
| GET | `/api/networks/{networkId}/sase-setups` | `SaseSetups.List`, `SaseSetups.NewlyDiscovered` | COVERED | preview |
| GET | `/api/networks/{networkId}/sase-setups/{name}` | `SaseSetups.Get` | COVERED | preview |
| GET | `/api/networks/{networkId}/scheduled-discoveries` | `DeviceDiscovery.ListScheduled` | COVERED | preview |
| GET | `/api/networks/{networkId}/scheduled-discoveries/{scheduledDiscoveryId}` | `DeviceDiscovery.GetScheduled` | COVERED | preview |
| GET | `/api/networks/{networkId}/scorecards` | `Scorecards.ForSnapshot`, `Scorecards.Definitions`, `Scorecards.Trends` | COVERED | preview |
| GET | `/api/networks/{networkId}/secret-stores` | `SecretStores.NetworkStores` | COVERED | preview |
| GET | `/api/networks/{networkId}/security-zones` | `Networks.SecurityZones` | COVERED | preview |
| GET | `/api/networks/{networkId}/snapshotRetentionPolicy` | `Networks.GetSnapshotRetentionPolicy` | COVERED | preview |
| GET | `/api/networks/{networkId}/snapshots` | `Snapshots.List`, `Snapshots.ListDocument`, `Compatibility.ListSnapshots`, `CollectorTasks.StartCollectionOperation`, `Predict.RunOperation`, `Snapshots.Collect`, `Snapshots.ForCollectionTask`, `Snapshots.Get`, `Snapshots.LatestCollected`, `Snapshots.LatestProcessed`, `Snapshots.Operation`, `Snapshots.ResolveID`, `ChangeReports.Compare` | COVERED | mixed |
| GET | `/api/networks/{networkId}/snmpCredentials` | `Credentials.ListSNMP`, `Credentials.ListSNMPCredentials`, `Performance.Readiness` | COVERED | preview |
| GET | `/api/networks/{networkId}/threat-exposure-analyses/{definitionId}` | `ThreatExposure.Status`, `ThreatExposure.DirectExposureDetails` | COVERED | preview |
| GET | `/api/networks/{networkId}/threat-exposure-definitions` | `ThreatExposure.ListDefinitions` | COVERED | preview |
| GET | `/api/networks/{networkId}/threat-exposure-definitions/{definitionId}` | `ThreatExposure.GetDefinition` | COVERED | preview |
| GET | `/api/networks/{networkId}/unhealthy-devices` | `Performance.UnhealthyDevices` | COVERED | preview |
| GET | `/api/networks/{networkId}/vulnerabilities` | `Vulnerabilities.List`, `Vulnerabilities.ListByOS` | COVERED | published |
| GET | `/api/networks/{networkId}/vulnerabilities/{cveId}` | `Vulnerabilities.Get` | COVERED | published |
| GET | `/api/networks/{networkId}/vulnerabilities/{cveId}/analyses` | `Vulnerabilities.Analyses` | COVERED | published |
| GET | `/api/networks/{networkId}/vulnerabilities/{cveId}/analyses/{os}` | `Vulnerabilities.Analysis` | COVERED | published |
| GET | `/api/networks/{networkId}/vulnerability-scanners` | `Integrations.ListNetworkVulnerabilityScanners` | COVERED | preview |
| GET | `/api/networks/{networkId}/wan-circuits` | `WanCircuits.List` | COVERED | published |
| GET | `/api/networks/{networkId}/wan-circuits/{wanCircuitName}` | `WanCircuits.Get` | COVERED | published |
| GET | `/api/nqe-run-metrics` | `NQE.RunMetrics` | COVERED | preview |
| GET | `/api/nqe/queries` | `NQE.ListQueries` | COVERED | published |
| GET | `/api/nqe/queries/{queryId}/history` | `NQERepository.History` | COVERED | preview |
| GET | `/api/nqe/queries/{queryId}/source-code` | `NQERepository.GetQueryByID` | COVERED | preview |
| GET | `/api/nqe/repos/org/commits/head` | `NQERepository.Head` | COVERED | preview |
| GET | `/api/nqe/repos/org/commits/head/queries` | `NQERepository.ListHeadQueries` | COVERED | preview |
| GET | `/api/nqe/repos/org/commits/{commitId}/queries` | `NQERepository.GetQuery` | COVERED | preview |
| GET | `/api/nqe/schema` | `NQE.Schema`, `NQE.SchemaAt` | COVERED | preview |
| GET | `/api/nqe/verificationQueries` | `Predict.ChangeSetNQEChecks` | COVERED | preview |
| GET | `/api/orgs/current` | `Organizations.Current` | COVERED | preview |
| GET | `/api/orgs/{orgId}/config` | `Properties.Organization`, `Properties.EffectiveOrganizationValue`, `Properties.DescribeOrganization` | COVERED | preview |
| GET | `/api/orgs/{orgId}/config/{property}` | `Properties.OrganizationValue`, `Properties.EffectiveOrganizationValue` | COVERED | preview |
| GET | `/api/orgs/{orgId}/licenses` | `Licensing.ListForOrg` | COVERED | preview |
| GET | `/api/orgs/{orgId}/platform-usage` | `Licensing.OrgUsage`, `Licensing.OrgCloudUsage` | COVERED | preview |
| GET | `/api/platform-usage` | `Licensing.Usage`, `Licensing.CCHUsage`, `Licensing.CCHUsedSince`, `Licensing.CCHHistory`, `Licensing.CCHDebug` | COVERED | preview |
| GET | `/api/predefinedChecks` | `Checks.ListPredefined` | COVERED | published |
| GET | `/api/predict-oses` | `Predict.PredictOSes` | COVERED | preview |
| GET | `/api/predict-oses/{vendorOs}/allowed-commands` | `Predict.AllowedCommands` | COVERED | preview |
| GET | `/api/public/csrf` | `Browser.PublicCSRFAPI`, `Browser.Login` | COVERED | preview |
| GET | `/api/secret-stores` | `SecretStores.List`, `SecretStores.Enabled`, `SecretStores.RequireEnabled`, `SecretStores.Ensure` | COVERED | preview |
| GET | `/api/secret-stores/{secretStoreId}` | `SecretStores.Get` | COVERED | preview |
| GET | `/api/snapshot-processing-queue` | `Snapshots.ProcessingQueue` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}` | `Snapshots.Download`, `Backups.SnapshotRestoreStatus` | COVERED | mixed |
| GET | `/api/snapshots/{snapshotId}/aliases` | `Aliases.List` | COVERED | published |
| GET | `/api/snapshots/{snapshotId}/aliases/{name}` | `Aliases.Get` | COVERED | published |
| GET | `/api/snapshots/{snapshotId}/checks` | `Checks.List`, `Compatibility.Checks`, `Checks.ExistingNames`, `Checks.ForScoring`, `Integrations.ListCheckIncidents` | COVERED | mixed |
| GET | `/api/snapshots/{snapshotId}/checks-report` | `Checks.CheckCategoryReport` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}/checks/{checkId}` | `Checks.Get`, `Integrations.CheckIncidentUpdateHistory` | COVERED | mixed |
| GET | `/api/snapshots/{snapshotId}/checksReport` | `Checks.ChecksReport` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}/collection-log` | `Snapshots.CollectionLog` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}/exceptions` | `Snapshots.Exceptions`, `Snapshots.ExceptionsText` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}/files/{fileName}` | `Snapshots.FileExcerpts` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}/logs` | `Snapshots.Logs` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}/metrics` | `Snapshots.Metrics` | COVERED | published |
| GET | `/api/snapshots/{snapshotId}/processEstimate` | `Snapshots.ProcessEstimate` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}/progress` | `Snapshots.Progress` | COVERED | preview |
| GET | `/api/snapshots/{snapshotId}/topology` | `Topology.List` | COVERED | published |
| GET | `/api/snapshots/{snapshotId}/topology/overrides` | `Topology.Overrides` | COVERED | preview |
| GET | `/api/software/client` | `SoftwareCentral.DownloadClientPackage` | COVERED | preview |
| GET | `/api/synthetic-device-queries` | `SyntheticNodes.CompatibleQueries` | COVERED | preview |
| GET | `/api/system-announcement` | `Banners.Announcement` | COVERED | preview |
| GET | `/api/system/fdb/size` | `Admin.FDBSize` | COVERED | preview |
| GET | `/api/system/fdb/usage` | `Admin.FDBUsage` | COVERED | preview |
| GET | `/api/trusted-certificates` | `TrustedCertificates.List` | COVERED | preview |
| GET | `/api/tsig-credentials` | `DNS.ListTSIGCredentials` | COVERED | preview |
| GET | `/api/users` | `Users.List`, `Users.ListWithRoles`, `Users.TwoFactorStatuses` | COVERED | mixed |
| GET | `/api/users/current` | `Users.Current`, `Browser.CurrentUser`, `Browser.CurrentSession`, `Users.CurrentSession`, `Users.Access` | COVERED | published |
| GET | `/api/users/current/nqe/changes` | `NQERepository.ListDrafts`, `NQERepository.GetDraft` | COVERED | preview |
| GET | `/api/users/current/tokens` | `Users.ListTokens` | COVERED | preview |
| GET | `/api/users/{userId}` | `Users.Get` | COVERED | published |
| GET | `/api/users/{userId}/roles` | `Users.Roles`, `Users.RolesDirect` | COVERED | preview |
| GET | `/api/users/{userId}/tokens` | `Users.ListTokensFor` | COVERED | preview |
| GET | `/api/version` | `Version.Get`, `Version.Reachable` | COVERED | published |
| GET | `/api/vm/instanceId` | `Licensing.Fingerprint` | COVERED | preview |
| GET | `/api/vulnerability-scanners` | `Integrations.ListVulnerabilityScanners` | COVERED | preview |
| GET | `/api/webhooks` | `Webhooks.List` | COVERED | preview |
| GET | `/login` | `Browser.LoginPageCSRF`, `Browser.Login` | COVERED | preview |
| GET | `/saml2/authenticate/{registrationId}` | `Browser.SAMLAuthenticationRequest` | COVERED | preview |
| PATCH | `/api/access-control-groups` | `AccessControl.AddLabels`, `AccessControl.RemoveLabels` | COVERED | preview |
| PATCH | `/api/admin/orgs/{orgId}` | `Organizations.Update` | COVERED | preview |
| PATCH | `/api/ai-chats/{chatId}` | `AI.RenameChat` | COVERED | preview |
| PATCH | `/api/backup-settings` | `Backups.UpdateSettings` | COVERED | preview |
| PATCH | `/api/backup-settings/storage` | `Backups.UpdateS3Storage` | COVERED | preview |
| PATCH | `/api/collection-settings` | `Collectors.PatchOrganizationSettings` | COVERED | preview |
| PATCH | `/api/collectors/{collectorId}/collection-settings` | `Collectors.PatchSettings` | COVERED | preview |
| PATCH | `/api/config/{property}/overrides` | `Properties.PatchNetworkOverrides` | COVERED | preview |
| PATCH | `/api/data-files/{dataFileName}` | `DataFiles.Patch` | COVERED | preview |
| PATCH | `/api/decorators/{name}` | `Decorators.Put` | COVERED | preview |
| PATCH | `/api/device-access-labels/{labelId}` | `AccessControl.UpdateDeviceAccessLabel` | COVERED | preview |
| PATCH | `/api/endpoint-profiles/{profileId}` | `Endpoints.UpdateProfile` | COVERED | published |
| PATCH | `/api/http-credentials/{credentialId}` | `Credentials.UpdateOrgHTTP` | COVERED | preview |
| PATCH | `/api/integrations/dns/groups/{name}` | `DNS.UpdateGroup` | COVERED | preview |
| PATCH | `/api/integrations/infoblox/instances/{instanceId}` | `Integrations.UpdateInfoblox` | COVERED | preview |
| PATCH | `/api/integrations/servicenow` | `Integrations.PatchServiceNow`, `Integrations.UpdateServiceNow` | COVERED | preview |
| PATCH | `/api/networks/{networkId}` | `Networks.Update` | COVERED | published |
| PATCH | `/api/networks/{networkId}/adjacent-networks/{adjacentNetworkName}` | `SyntheticNodes.SetQuery` | COVERED | next |
| PATCH | `/api/networks/{networkId}/assets` | `EdgeAssets.SetCriticality`, `EdgeAssets.RemoveCriticality` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/atlas` | `Locations.Assign` | COVERED | published |
| PATCH | `/api/networks/{networkId}/change-sets` | `Predict.PatchChangeSetsTags` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/change-sets/{changeSetId}` | `Predict.UpdateChangeSet` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/change-sets/{changeSetId}/checks/{checkId}` | `Predict.UpdateChangeSetCheck` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/change-sets/{changeSetId}/commits/{commitId}` | `Predict.EditCommitNote` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/scopes/{scopeId}/rulebases/{rulebaseId}/security-rules/{uuid}` | `Predict.EditSecurityRule`, `Predict.MoveSecurityRule` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/classic-devices` | `ClassicDevices.PatchMany` | COVERED | published |
| PATCH | `/api/networks/{networkId}/classic-devices/{deviceName}` | `ClassicDevices.Patch` | COVERED | published |
| PATCH | `/api/networks/{networkId}/cli-credentials` | `Credentials.CreateCLIMany` | COVERED | published |
| PATCH | `/api/networks/{networkId}/cli-credentials/{credentialId}` | `Credentials.UpdateCLI` | COVERED | published |
| PATCH | `/api/networks/{networkId}/cloud-managed-setups/{setupName}` | `CloudManagedSetups.PatchMeraki` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/cloudAccounts/{accountName}` | `CloudAccounts.Update`, `CloudAccounts.Patch` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/controller-managed-setups` | `ControllerManagedSetups.PatchMany` | COVERED | published |
| PATCH | `/api/networks/{networkId}/controller-managed-setups/{setupName}` | `ControllerManagedSetups.Patch` | COVERED | published |
| PATCH | `/api/networks/{networkId}/controller-managed-setups/{setupName}/controllers/{name}` | `ControllerManagedSetups.PatchController` | COVERED | published |
| PATCH | `/api/networks/{networkId}/controller-managed-setups/{setupName}/managed-devices/{name}` | `ControllerManagedSetups.PatchManagedDevice` | COVERED | published |
| PATCH | `/api/networks/{networkId}/custom-command-groups/{groupName}` | `CustomCommandGroups.Update` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/data-connectors/{name}` | `DataConnectors.Update` | COVERED | published |
| PATCH | `/api/networks/{networkId}/device-tags/{tagName}` | `DeviceTags.UpdateTag` | COVERED | published |
| PATCH | `/api/networks/{networkId}/edge-assets/{assetName}` | `EdgeAssets.Update` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/encryptors/{deviceName}` | `SyntheticNodes.PatchEncryptor` | COVERED | published |
| PATCH | `/api/networks/{networkId}/endpoints` | `Endpoints.PatchMany` | COVERED | published |
| PATCH | `/api/networks/{networkId}/endpoints/{name}` | `Endpoints.Patch` | COVERED | published |
| PATCH | `/api/networks/{networkId}/http-credentials` | `Credentials.CreateHTTPMany` | COVERED | published |
| PATCH | `/api/networks/{networkId}/http-credentials/{credentialId}` | `Credentials.UpdateHTTPWithResult`, `Credentials.UpdateHTTP` | COVERED | published |
| PATCH | `/api/networks/{networkId}/internet-node` | `SyntheticNodes.SetQuery`, `SyntheticNodes.SetInternetExcludedSubnets` | COVERED | published |
| PATCH | `/api/networks/{networkId}/intranet-nodes/{nodeName}` | `SyntheticNodes.SetQuery` | COVERED | published |
| PATCH | `/api/networks/{networkId}/jumpServers/{jumpServerId}` | `JumpServers.Update` | COVERED | published |
| PATCH | `/api/networks/{networkId}/l2-vpns/{l2VpnName}` | `SyntheticNodes.SetQuery` | COVERED | published |
| PATCH | `/api/networks/{networkId}/l3-transit-networks/{name}` | `SyntheticNodes.PatchL3TransitNetwork` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/l3-vpns/{l3VpnName}` | `SyntheticNodes.SetQuery` | COVERED | published |
| PATCH | `/api/networks/{networkId}/link-overrides` | `Topology.EditNetworkOverrides` | COVERED | published |
| PATCH | `/api/networks/{networkId}/locations` | `Locations.PatchMany` | COVERED | published |
| PATCH | `/api/networks/{networkId}/locations/{locationId}` | `Locations.Patch` | COVERED | published |
| PATCH | `/api/networks/{networkId}/locations/{locationId}/clusters/{clusterName}` | `Locations.PatchCluster` | COVERED | published |
| PATCH | `/api/networks/{networkId}/map-directories/{directory}` | `NetworkMaps.EditDirectory` | COVERED | next |
| PATCH | `/api/networks/{networkId}/maps/{mapId}` | `NetworkMaps.Update` | COVERED | next |
| PATCH | `/api/networks/{networkId}/maps/{mapId}/devices` | `NetworkMaps.EditDevices` | COVERED | next |
| PATCH | `/api/networks/{networkId}/maps/{mapId}/hidden-links` | `NetworkMaps.EditHiddenLinks` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/maps/{mapId}/interface-settings` | `NetworkMaps.EditInterfaceSettings` | COVERED | next |
| PATCH | `/api/networks/{networkId}/maps/{mapId}/link-appearance-rules/{ruleId}` | `NetworkMaps.EditLinkAppearanceRule` | COVERED | next |
| PATCH | `/api/networks/{networkId}/micro-segmentation-setups/{setupName}` | `MicroSegmentation.UpdateIllumio` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/performance/settings` | `Collectors.SetPerformanceCollection`, `Performance.PatchSettings` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/proxies/{proxyId}` | `Proxies.Update` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/rapid7-sources/{sourceName}` | `Integrations.UpdateRapid7` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/sase-setups/{name}` | `SaseSetups.Patch` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/snmpCredentials/{credentialId}` | `Credentials.UpdateSNMP`, `Credentials.UpdateSNMPCredential` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/tenable-sources/{sourceName}` | `Integrations.UpdateTenableSC` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/threat-exposure-definitions/{definitionId}` | `ThreatExposure.UpdateDefinition` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/vulnerability-scanners/{name}` | `Integrations.SetNetworkVulnerabilityScannerInclude` | COVERED | preview |
| PATCH | `/api/networks/{networkId}/wan-circuits/{wanCircuitName}` | `WanCircuits.Patch` | COVERED | published |
| PATCH | `/api/secret-stores` | `SecretStores.SetEnabled` | COVERED | preview |
| PATCH | `/api/secret-stores/{secretStoreId}` | `SecretStores.Update`, `SecretStores.ReplaceAuth`, `SecretStores.Ensure` | COVERED | preview |
| PATCH | `/api/snapshots/{snapshotId}` | `Snapshots.Favorite`, `Snapshots.SetNote`, `Snapshots.Unfavorite` | COVERED | preview |
| PATCH | `/api/snapshots/{snapshotId}/checks/{checkId}` | `Checks.Update` | COVERED | preview |
| PATCH | `/api/system-managed-decorators/{name}` | `Decorators.SetManagedEnabled` | COVERED | preview |
| PATCH | `/api/tsig-credentials/{credentialId}` | `DNS.UpdateTSIGCredential` | COVERED | preview |
| PATCH | `/api/users` | `Users.BulkSetEnabled` | COVERED | preview |
| PATCH | `/api/users/{userId}` | `Admin.PatchUser`, `Users.Patch` | COVERED | published |
| PATCH | `/api/vulnerability-scanners/{name}` | `Integrations.UpdateVulnerabilityScanner` | COVERED | preview |
| PATCH | `/api/webhooks/{name}` | `Webhooks.Update` | COVERED | preview |
| POST | `/api/access-control-groups` | `AccessControl.CreateGroup` | COVERED | preview |
| POST | `/api/access-control-groups/{groupId}` | `AccessControl.UpdateGroup` | COVERED | preview |
| POST | `/api/access-control-groups/{groupId}/network-roles/{networkId}` | `AccessControl.SetGroupNetworkRole` | COVERED | preview |
| POST | `/api/admin/orgs` | `Organizations.Create` | COVERED | preview |
| POST | `/api/admin/orgs/{orgId}` | `Organizations.SetEnabled`, `Organizations.DeleteOrgCleanly` | COVERED | preview |
| POST | `/api/ai-chats` | `AI.StartChat`, `AI.StartChatOperation` | COVERED | preview |
| POST | `/api/ai-chats/{chatId}/messages` | `AI.AddMessage` | COVERED | preview |
| POST | `/api/approved-cli-commands` | `Endpoints.AssessCLICommands`, `Endpoints.UpdateApprovedCLICommands` | COVERED | preview |
| POST | `/api/backup-settings` | `Backups.SetS3BucketOwnership` | COVERED | preview |
| POST | `/api/backups` | `Backups.Trigger`, `Backups.CancelOperation` | COVERED | preview |
| POST | `/api/collector-tasks` | `CollectorTasks.Start`, `Compatibility.StartCollectorTask`, `CollectorTasks.StartCollectionOperation`, `CollectorTasks.StartOperation`, `Snapshots.Collect` | COVERED | published |
| POST | `/api/collector-tasks/{taskId}` | `CollectorTasks.Stop` | COVERED | published |
| POST | `/api/collectors` | `Collectors.Register`, `Collectors.UpgradeAll` | COVERED | preview |
| POST | `/api/collectors/{collectorName}` | `Collectors.Upgrade` | COVERED | preview |
| POST | `/api/custom-banners` | `Banners.Create` | COVERED | preview |
| POST | `/api/cve-index` | `CVEIndex.UpdateFromSoftwareCentral` | COVERED | preview |
| POST | `/api/data-files` | `DataFiles.InferSchema`, `DataFiles.Add` | COVERED | preview |
| POST | `/api/data-files/{dataFileName}` | `DataFiles.ReplaceContent`, `DataFiles.AssessReplacement` | COVERED | preview |
| POST | `/api/device-access-labels` | `AccessControl.CreateDeviceAccessLabel` | COVERED | preview |
| POST | `/api/diffs/{snapshotAId}/{snapshotBId}/config-summary-assists` | `AIAssist.SummarizeConfigDiff` | COVERED | preview |
| POST | `/api/diffs/{snapshotAId}/{snapshotBId}/impact-summary-assists` | `AIAssist.SummarizeChangeImpact` | COVERED | preview |
| POST | `/api/endpoint-profiles` | `Endpoints.CreateProfile`, `Endpoints.CreateProfileDefinition` | COVERED | published |
| POST | `/api/fwd-app-connection` | `FwdAppConnection.Test` | COVERED | preview |
| POST | `/api/http-credentials` | `Credentials.CreateOrgHTTP` | COVERED | preview |
| POST | `/api/integrations/dns` | `DNS.Enable`, `DNS.Disable` | COVERED | preview |
| POST | `/api/integrations/dns/groups` | `DNS.CreateGroup` | COVERED | preview |
| POST | `/api/integrations/dns/groups/{name}` | `DNS.TransferZone` | COVERED | preview |
| POST | `/api/integrations/infoblox/instances` | `Integrations.CreateInfoblox` | COVERED | preview |
| POST | `/api/integrations/servicenow-cmdb` | `Integrations.ServiceNowCMDBSchema`, `Integrations.EnableServiceNowCMDB`, `Integrations.ServiceNowCMDBDiscoverySources`, `Integrations.ServiceNowCMDBConfigurationItems`, `Integrations.DisableServiceNowCMDB`, `Integrations.PushServiceNowCMDB` | COVERED | preview |
| POST | `/api/integrations/servicenow-cmdb/configuration` | `Integrations.SaveServiceNowCMDB` | COVERED | preview |
| POST | `/api/integrations/servicenow-cmdb/test` | `Integrations.TestServiceNowCMDB` | COVERED | preview |
| POST | `/api/integrations/servicenow/incidents` | `Integrations.CloseServiceNowIncidents` | COVERED | preview |
| POST | `/api/integrations/servicenow/incidents/{incidentNumber}` | `Integrations.CloseServiceNowIncident` | COVERED | preview |
| POST | `/api/internal/networks/{networkId}/performance` | `Performance.GenerateSynthetic` | COVERED | preview |
| POST | `/api/internal/nqe/queries/{queryId}/explain` | `NQE.ExplainQuery` | COVERED | preview |
| POST | `/api/internal/snapshots/{snapshotId}/protocol-modeling` | `Predict.TriggerProtocolModeling`, `Predict.RetriggerProtocolModeling` | COVERED | preview |
| POST | `/api/internal/snapshots/{snapshotId}/verify-predict-modeling` | `Predict.VerifyPredictModeling` | COVERED | preview |
| POST | `/api/internal/users/current/nqe/queries/explain` | `NQE.ExplainPath` | COVERED | preview |
| POST | `/api/licenses` | `Licensing.Apply`, `Licensing.Decode` | COVERED | preview |
| POST | `/api/networks` | `Networks.Create` | COVERED | published |
| POST | `/api/networks/{networkId}/adjacent-networks` | `SyntheticNodes.ComputeQuery`, `SyntheticNodes.Backdate` | COVERED | preview |
| POST | `/api/networks/{networkId}/bgp-prefix-details` | `Routing.PrefixDetails` | COVERED | preview |
| POST | `/api/networks/{networkId}/bgp-prefix-search` | `Routing.PrefixSearch` | COVERED | preview |
| POST | `/api/networks/{networkId}/bgp-prefix-trace` | `Routing.PrefixTrace` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-set-directories/{dirPath}` | `Predict.AddChangeSetDirectory`, `Predict.RenameChangeSetDirectory`, `Predict.MoveChangeSetDirectory`, `Predict.MoveChangeSetToDirectory`, `Predict.MoveChangeSetsToDirectory` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets` | `Predict.CreateChangeSet`, `Predict.DeleteChangeSets` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}` | `Predict.Run`, `Predict.RunOperation`, `Predict.DuplicateChangeSet`, `Predict.DuplicateChangeSetToNetwork` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/checks` | `Predict.AddChangeSetCheck` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/commits` | `Predict.Commit`, `Predict.CommitWithOptions` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/commits/{commitId}` | `Predict.RestoreCommit`, `Predict.RestoreCommitAsNew` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}` | `Predict.DiscardAllDeviceChanges` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/scopes/{scopeId}/rulebases/{rulebaseId}/security-rules` | `Predict.AddSecurityRule` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{deviceName}/scopes/{scopeId}/rulebases/{rulebaseId}/security-rules/{uuid}` | `Predict.DiscardSecurityRuleChange` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{device}/cli-assists` | `AIAssist.GeneratePredictCLI` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{device}/commands` | `Predict.ValidateCommands`, `Predict.PrettifyCommands` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/devices/{device}/config` | `Predict.PreviewCommandsConfig` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/draft/devices/{device}/bgp-advertisements` | `Predict.StageBGPAdvertisement`, `Predict.StageBGPAdvertisements`, `Predict.WithdrawBGPAdvertisement`, `Predict.WithdrawBGPAdvertisements`, `Predict.RestoreBGPAdvertisement`, `Predict.RestoreBGPAdvertisements` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/overview-assists` | `AIAssist.GeneratePredictOverview` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/servicenow/change-requests` | `Integrations.CreateChangeSetChangeRequest` | COVERED | preview |
| POST | `/api/networks/{networkId}/change-sets/{changeSetId}/servicenow/change-requests/{sysId}/attachments` | `Integrations.AttachToChangeSetChangeRequest` | COVERED | preview |
| POST | `/api/networks/{networkId}/classic-devices` | `ClassicDevices.PutBatch`, `ClassicDevices.Create`, `ClassicDevices.CreateWithAPIKey`, `ClassicDevices.GetMany`, `ClassicDevices.ResolveGlobs`, `ClassicDevices.AddMany`, `ClassicDevices.DeleteMany`, `ClassicDevices.DeleteAll` | COVERED | mixed |
| POST | `/api/networks/{networkId}/cli-credentials` | `Credentials.CreateCLI` | COVERED | published |
| POST | `/api/networks/{networkId}/cloud-managed-setup-tests` | `CloudManagedSetups.TestMeraki` | COVERED | preview |
| POST | `/api/networks/{networkId}/cloud-managed-setups` | `CloudManagedSetups.CreateMist`, `CloudManagedSetups.CreateMeraki` | COVERED | preview |
| POST | `/api/networks/{networkId}/cloud-managed-setups/{setupName}` | `CloudManagedSetups.DiscoverMist`, `CloudManagedSetups.DiscoverMeraki` | COVERED | preview |
| POST | `/api/networks/{networkId}/cloudAccounts` | `CloudAccounts.Create` | COVERED | preview |
| POST | `/api/networks/{networkId}/cloudAccounts/{accountName}/credential` | `CloudAccounts.UpdateCredential` | COVERED | preview |
| POST | `/api/networks/{networkId}/cloudAccounts/{accountName}/discovery` | `CloudAccounts.Discover` | COVERED | preview |
| POST | `/api/networks/{networkId}/cloudAccounts/{accountName}/test` | `CloudAccounts.Test` | COVERED | preview |
| POST | `/api/networks/{networkId}/collection-schedules` | `CollectionSchedules.Create` | COVERED | published |
| POST | `/api/networks/{networkId}/connectivityTests/bulkStart` | `ConnectivityTests.BulkStart` | COVERED | preview |
| POST | `/api/networks/{networkId}/connectivityTests/bulkStop` | `ConnectivityTests.BulkStop` | COVERED | preview |
| POST | `/api/networks/{networkId}/connectivityTests/{deviceName}/start` | `ConnectivityTests.Start` | COVERED | preview |
| POST | `/api/networks/{networkId}/connectivityTests/{deviceName}/stop` | `ConnectivityTests.Stop` | COVERED | preview |
| POST | `/api/networks/{networkId}/controller-managed-setup-tests` | `ControllerManagedSetups.TestSetup` | COVERED | published |
| POST | `/api/networks/{networkId}/controller-managed-setups` | `ControllerManagedSetups.Create`, `ControllerManagedSetups.CreateMigratingClassic`, `ControllerManagedSetups.Test`, `ControllerManagedSetups.DeleteMany` | COVERED | published |
| POST | `/api/networks/{networkId}/controller-managed-setups/{setupName}/controllers/{name}` | `ControllerManagedSetups.TestController` | COVERED | published |
| POST | `/api/networks/{networkId}/controller-managed-setups/{setupName}/managed-devices/{name}` | `ControllerManagedSetups.TestManagedDevice` | COVERED | published |
| POST | `/api/networks/{networkId}/custom-command-groups` | `CustomCommandGroups.Create`, `CustomCommandGroups.Validate` | COVERED | preview |
| POST | `/api/networks/{networkId}/data-connectors` | `DataConnectors.Add` | COVERED | published |
| POST | `/api/networks/{networkId}/data-connectors/{name}` | `DataConnectors.Test` | COVERED | published |
| POST | `/api/networks/{networkId}/data-files/{dataFileName}` | `DataFiles.AddToNetwork` | COVERED | preview |
| POST | `/api/networks/{networkId}/decorations` | `Decorators.Decorate` | COVERED | preview |
| POST | `/api/networks/{networkId}/device-health` | `Performance.DevicesHealth` | COVERED | preview |
| POST | `/api/networks/{networkId}/device-metrics-history` | `Performance.DeviceMetricHistory`, `Performance.DeviceMetricHistoryDocument` | COVERED | preview |
| POST | `/api/networks/{networkId}/device-tags` | `DeviceTags.AddBatch`, `DeviceTags.AddBatchTo`, `DeviceTags.RemoveBatchFrom`, `DeviceTags.AddBatchToAt`, `DeviceTags.RemoveBatchFromAt`, `DeviceTags.Create`, `DeviceTags.RemoveAllFrom`, `DeviceTags.ReplaceAllFor` | COVERED | published |
| POST | `/api/networks/{networkId}/device-tags/{tagName}` | `DeviceTags.AddTagTo`, `DeviceTags.RemoveTagFrom` | COVERED | published |
| POST | `/api/networks/{networkId}/deviceDiscovery` | `DeviceDiscovery.Start`, `DeviceDiscovery.Stop` | COVERED | preview |
| POST | `/api/networks/{networkId}/endpoints` | `Endpoints.AddBatch`, `Endpoints.Create`, `Endpoints.DeleteMany` | COVERED | published |
| POST | `/api/networks/{networkId}/http-credentials` | `Credentials.CreateHTTP`, `ClassicDevices.CreateWithAPIKey` | COVERED | published |
| POST | `/api/networks/{networkId}/inferred-hosts` | `EdgeAssets.AddInferredHosts` | COVERED | preview |
| POST | `/api/networks/{networkId}/interface-metrics-history` | `Performance.InterfaceMetricHistory`, `Performance.InterfaceMetricHistoryDocument` | COVERED | preview |
| POST | `/api/networks/{networkId}/internet-node` | `SyntheticNodes.ComputeQuery`, `SyntheticNodes.Backdate` | COVERED | preview |
| POST | `/api/networks/{networkId}/internet-node/connections` | `SyntheticNodes.AddConnection` | COVERED | published |
| POST | `/api/networks/{networkId}/intranet-nodes` | `SyntheticNodes.ComputeQuery`, `SyntheticNodes.Backdate` | COVERED | preview |
| POST | `/api/networks/{networkId}/intranet-nodes/{nodeName}/connections` | `SyntheticNodes.AddConnection` | COVERED | published |
| POST | `/api/networks/{networkId}/jumpServers` | `JumpServers.Create`, `JumpServers.CreateLegacy`, `JumpServers.CreateWithPassword` | COVERED | published |
| POST | `/api/networks/{networkId}/l2-vpns` | `SyntheticNodes.ComputeQuery`, `SyntheticNodes.Backdate` | COVERED | preview |
| POST | `/api/networks/{networkId}/l2-vpns/{l2VpnName}/connections` | `SyntheticNodes.AddL2Connection` | COVERED | published |
| POST | `/api/networks/{networkId}/l3-transit-networks` | `SyntheticNodes.BackdateL3TransitNetworks`, `SyntheticNodes.ComputeL3TransitQuery` | COVERED | preview |
| POST | `/api/networks/{networkId}/l3-transit-networks/{name}/connections` | `SyntheticNodes.AddL3TransitConnection` | COVERED | preview |
| POST | `/api/networks/{networkId}/l3-vpns` | `SyntheticNodes.ComputeQuery`, `SyntheticNodes.Backdate` | COVERED | preview |
| POST | `/api/networks/{networkId}/l3-vpns/{l3VpnName}/connections` | `SyntheticNodes.AddConnection` | COVERED | published |
| POST | `/api/networks/{networkId}/link-overrides` | `Topology.BackdateLinkOverrides` | COVERED | published |
| POST | `/api/networks/{networkId}/locations` | `Locations.Create` | COVERED | published |
| POST | `/api/networks/{networkId}/locations/{locationId}/clusters` | `Locations.CreateCluster` | COVERED | published |
| POST | `/api/networks/{networkId}/maps` | `NetworkMaps.Create` | COVERED | next |
| POST | `/api/networks/{networkId}/maps/{mapId}/link-appearance-rules` | `NetworkMaps.AddLinkAppearanceRule` | COVERED | next |
| POST | `/api/networks/{networkId}/micro-segmentation-setup-tests` | `MicroSegmentation.TestIllumio` | COVERED | preview |
| POST | `/api/networks/{networkId}/micro-segmentation-setups` | `MicroSegmentation.CreateIllumio` | COVERED | preview |
| POST | `/api/networks/{networkId}/micro-segmentation-setups/{setupName}` | `MicroSegmentation.TestIllumioSetup`, `MicroSegmentation.DiscoverIllumio`, `MicroSegmentation.CancelIllumioDiscovery` | COVERED | preview |
| POST | `/api/networks/{networkId}/nqe-executions` | `NQE.Start`, `NQE.StartOperation` | COVERED | published |
| POST | `/api/networks/{networkId}/paths-bulk` | `Networks.PathsBulk` | COVERED | published |
| POST | `/api/networks/{networkId}/paths-bulk-seq` | `Networks.PathsBulkSeq` | COVERED | published |
| POST | `/api/networks/{networkId}/performance` | `Performance.UploadWithIdentity`, `Performance.Upload`, `Performance.UploadPayload`, `Performance.UploadPayloadWithIdentity` | COVERED | preview |
| POST | `/api/networks/{networkId}/proxies` | `Proxies.Create` | COVERED | preview |
| POST | `/api/networks/{networkId}/rapid7-sources` | `Integrations.CreateRapid7` | COVERED | preview |
| POST | `/api/networks/{networkId}/rp-prefix-details` | `Routing.RPPrefixDetails` | COVERED | preview |
| POST | `/api/networks/{networkId}/rp-prefix-search` | `Routing.RPPrefixSearch` | COVERED | preview |
| POST | `/api/networks/{networkId}/rp-prefix-trace` | `Routing.RPPrefixTrace` | COVERED | preview |
| POST | `/api/networks/{networkId}/sase-setups` | `SaseSetups.Create`, `SaseSetups.Test` | COVERED | preview |
| POST | `/api/networks/{networkId}/sase-setups/{name}` | `SaseSetups.TestSetup` | COVERED | preview |
| POST | `/api/networks/{networkId}/sase-setups/{name}/connectors` | `SaseSetups.TestConnectors` | COVERED | preview |
| POST | `/api/networks/{networkId}/sase-setups/{name}/connectors/{connectorId}` | `SaseSetups.TestConnector` | COVERED | preview |
| POST | `/api/networks/{networkId}/scheduled-discoveries` | `DeviceDiscovery.CreateScheduled` | COVERED | preview |
| POST | `/api/networks/{networkId}/secret-stores/{secretStoreId}` | `SecretStores.TestFetch` | COVERED | preview |
| POST | `/api/networks/{networkId}/snapshotRetentionPolicy/trigger` | `Networks.PreviewSnapshotRetention` | COVERED | preview |
| POST | `/api/networks/{networkId}/snapshots` | `Snapshots.Upload`, `Snapshots.UploadMergeCompatibility`, `Snapshots.StartUploadOperation`, `Snapshots.MergeIntoLatest`, `Snapshots.MergeFileIntoLatest` | COVERED | mixed |
| POST | `/api/networks/{networkId}/snmpCredentials` | `Credentials.CreateSNMP`, `Credentials.CreateSNMPCredential` | COVERED | preview |
| POST | `/api/networks/{networkId}/tenable-sources` | `Integrations.CreateTenableSC`, `Integrations.TestTenableSC` | COVERED | preview |
| POST | `/api/networks/{networkId}/threat-exposure-analyses/{definitionId}` | `ThreatExposure.Evaluate`, `ThreatExposure.CriticalAssetsSummary`, `ThreatExposure.TransitiveExposureDetails` | COVERED | preview |
| POST | `/api/networks/{networkId}/threat-exposure-definitions` | `ThreatExposure.CreateDefinition`, `ThreatExposure.ResolveDefinition` | COVERED | preview |
| POST | `/api/networks/{networkId}/trace` | `Trace.Explain`, `Trace.ExplainQuery`, `Trace.Trace`, `Trace.TraceFor` | COVERED | preview |
| POST | `/api/networks/{networkId}/trace-facets` | `Trace.Explain`, `Trace.ExplainQuery`, `Trace.Facets`, `Trace.FacetsQuery`, `ChangeReports.Compare` | COVERED | preview |
| POST | `/api/networks/{networkId}/unhealthy-interfaces` | `Performance.UnhealthyInterfaces` | COVERED | preview |
| POST | `/api/networks/{networkId}/vulnerabilities/{cveId}/analyses/{os}/rules` | `Vulnerabilities.AppendAnalysisRule` | COVERED | published |
| POST | `/api/networks/{networkId}/wan-circuits` | `WanCircuits.Backdate` | COVERED | preview |
| POST | `/api/networks/{networkId}/workspaces` | `Networks.CreateWorkspace` | COVERED | published |
| POST | `/api/nqe` | `NQE.ACLCounts`, `NQE.ACLEntries`, `NQE.ACLEntriesWith`, `NQE.BGPSessions`, `NQE.DiffSource`, `NQE.InterfaceAdmin`, `NQE.LLDPAdjacencies`, `NQE.Run`, `NQE.RunAll`, `ChangeReports.Compare` | COVERED | published |
| POST | `/api/nqe-diffs/{before}/{after}` | `NQE.Diff` | COVERED | published |
| POST | `/api/nqe/doc-assists` | `AIAssist.AskNQEDocs` | COVERED | preview |
| POST | `/api/nqe/doc-assists/{docAssistId}/followup` | `AIAssist.SuggestNQEDocFollowups` | COVERED | preview |
| POST | `/api/nqe/query-assists` | `AIAssist.GenerateNQEQuery` | COVERED | preview |
| POST | `/api/nqe/queryResults` | `NQE.CheckResult` | COVERED | preview |
| POST | `/api/nqe/repos/fwd/commits/head/queries` | `NQERepository.ExportForwardSources` | COVERED | preview |
| POST | `/api/nqe/repos/org/commits` | `NQERepository.Commit`, `NQERepository.CommitDryRun` | COVERED | preview |
| POST | `/api/nqe/summary-assists` | `AIAssist.SummarizeNQEQuery` | COVERED | preview |
| POST | `/api/orgs/current/collectors/resetPassword` | `Collectors.ResetKey` | COVERED | preview |
| POST | `/api/orgs/{orgId}/licenses/{licenseId}` | `Licensing.InvalidateForOrg`, `Licensing.ActivateForOrg` | COVERED | preview |
| POST | `/api/orgs/{orgId}/users` | `Admin.CreateOrganizationUser` | COVERED | preview |
| POST | `/api/secret-store-tests` | `SecretStores.Test` | COVERED | preview |
| POST | `/api/secret-stores` | `SecretStores.Create`, `SecretStores.Ensure` | COVERED | preview |
| POST | `/api/secret-stores/{secretStoreId}` | `SecretStores.TestSaved` | COVERED | preview |
| POST | `/api/snapshots/{snapshotId}` | `Snapshots.Reprocess`, `Snapshots.Invalidate`, `Snapshots.ExportSubset`, `Snapshots.ExportSubsetCompatibility`, `Snapshots.ComputeAdvancedReachability`, `Snapshots.Export`, `Backups.RestoreSnapshot`, `Snapshots.ReprocessInvalidated` | COVERED | mixed |
| POST | `/api/snapshots/{snapshotId}/checks` | `Checks.CreatePersistent`, `Checks.Create`, `Integrations.AddCheckIncidents`, `Integrations.RefreshCheckIncidents` | COVERED | mixed |
| POST | `/api/snapshots/{snapshotId}/checks/{checkId}` | `Integrations.AddCheckIncident`, `Integrations.LinkCheckIncident`, `Integrations.UnlinkCheckIncident` | COVERED | preview |
| POST | `/api/snapshots/{snapshotId}/ientrychecks` | `Predict.RunIEntryChecks` | COVERED | preview |
| POST | `/api/snapshots/{snapshotId}/topology/overrides` | `Topology.EditOverrides` | COVERED | preview |
| POST | `/api/system/fdb/gc` | `Admin.PurgeFDBGarbage` | COVERED | preview |
| POST | `/api/trusted-certificates` | `TrustedCertificates.Add`, `TrustedCertificates.Apply`, `TrustedCertificates.ApplyOperations` | COVERED | preview |
| POST | `/api/tsig-credentials` | `DNS.CreateTSIGCredential` | COVERED | preview |
| POST | `/api/users` | `Users.Create` | COVERED | published |
| POST | `/api/users/current/nqe/changes` | `NQERepository.DeleteDirectory`, `NQERepository.AddDirectory`, `NQERepository.AddQuery`, `NQERepository.DeleteQuery`, `NQERepository.EditQuery`, `NQERepository.ExportOrgSources`, `NQERepository.DiscardChanges` | COVERED | preview |
| POST | `/api/users/current/password` | `Users.ResetPassword` | COVERED | preview |
| POST | `/api/users/current/tokens` | `Users.CreateToken` | COVERED | preview |
| POST | `/api/users/{userId}/roles/network/{networkId}` | `Users.SetNetworkRole` | COVERED | preview |
| POST | `/api/users/{userId}/roles/network/{networkId}/{role}` | `Users.AddNetworkRole` | COVERED | preview |
| POST | `/api/users/{userId}/roles/org/ADMIN` | `Admin.GrantOrganizationAdmin`, `Users.GrantOrgAdmin` | COVERED | preview |
| POST | `/api/users/{userId}/supported-orgs` | `Admin.AddSupportedOrganization` | COVERED | preview |
| POST | `/api/vulnerability-scanner-tests` | `Integrations.TestVulnerabilityScanner` | COVERED | preview |
| POST | `/api/vulnerability-scanners` | `Integrations.CreateVulnerabilityScanner` | COVERED | preview |
| POST | `/api/vulnerability-scanners/{name}` | `Integrations.CollectVulnerabilityScanner` | COVERED | preview |
| POST | `/api/webhooks` | `Webhooks.Create`, `Webhooks.TestNew` | COVERED | preview |
| POST | `/login` | `Browser.LoginLegacy`, `Browser.Login` | COVERED | preview |
| POST | `/login/saml2/sso/{registrationId}` | `Browser.SAMLAssertionConsumer` | COVERED | unverified |
| PUT | `/api/auth/saml-settings` | `SAML.PutSettings` | COVERED | preview |
| PUT | `/api/config/{property}` | `Properties.SetCurrent` | COVERED | preview |
| PUT | `/api/custom-banners/{bannerId}` | `Banners.Replace` | COVERED | preview |
| PUT | `/api/cve-index` | `CVEIndex.Put` | COVERED | published |
| PUT | `/api/deployment-config/{property}` | `Configuration.SetDeployment` | COVERED | preview |
| PUT | `/api/global-config/{property}` | `Properties.SetGlobal` | COVERED | preview |
| PUT | `/api/networks/{networkId}/change-sets/{changeSetId}/draft/devices/{device}/commands` | `Predict.StageCommands` | COVERED | preview |
| PUT | `/api/networks/{networkId}/change-sets/{changeSetId}/draft/devices/{device}/config` | `Predict.SaveDeviceConfig` | COVERED | preview |
| PUT | `/api/networks/{networkId}/classic-devices/{deviceName}` | `ClassicDevices.Put` | COVERED | published |
| PUT | `/api/networks/{networkId}/collection-schedules/{scheduleId}` | `CollectionSchedules.Replace` | COVERED | published |
| PUT | `/api/networks/{networkId}/collector` | `Collectors.Attach` | COVERED | preview |
| PUT | `/api/networks/{networkId}/config/{property}` | `Properties.SetNetwork` | COVERED | preview |
| PUT | `/api/networks/{networkId}/encryptors` | `SyntheticNodes.ReplaceEncryptors` | COVERED | published |
| PUT | `/api/networks/{networkId}/encryptors/{deviceName}` | `SyntheticNodes.PutEncryptor` | COVERED | published |
| PUT | `/api/networks/{networkId}/internet-node` | `SyntheticNodes.PutInternetNode`, `SyntheticNodes.Put` | COVERED | published |
| PUT | `/api/networks/{networkId}/intranet-nodes` | `SyntheticNodes.ReplaceIntranetNodes` | COVERED | published |
| PUT | `/api/networks/{networkId}/intranet-nodes/{nodeName}` | `SyntheticNodes.PutIntranetNode`, `SyntheticNodes.Put` | COVERED | published |
| PUT | `/api/networks/{networkId}/l2-vpns` | `SyntheticNodes.ReplaceL2VPNs` | COVERED | published |
| PUT | `/api/networks/{networkId}/l2-vpns/{l2VpnName}` | `SyntheticNodes.PutL2VPN` | COVERED | published |
| PUT | `/api/networks/{networkId}/l3-transit-networks` | `SyntheticNodes.ReplaceL3TransitNetworks` | COVERED | preview |
| PUT | `/api/networks/{networkId}/l3-transit-networks/{name}` | `SyntheticNodes.PutL3TransitNetwork` | COVERED | preview |
| PUT | `/api/networks/{networkId}/l3-vpns` | `SyntheticNodes.ReplaceL3VPNs` | COVERED | published |
| PUT | `/api/networks/{networkId}/l3-vpns/{l3VpnName}` | `SyntheticNodes.PutL3VPN`, `SyntheticNodes.Put` | COVERED | published |
| PUT | `/api/networks/{networkId}/link-overrides` | `Topology.SetNetworkOverrides` | COVERED | published |
| PUT | `/api/networks/{networkId}/locations` | `Locations.CreateAll` | COVERED | published |
| PUT | `/api/networks/{networkId}/locations/{locationId}/clusters` | `Locations.ReplaceClusters` | COVERED | published |
| PUT | `/api/networks/{networkId}/map-directories/{directory}` | `NetworkMaps.CreateDirectory` | COVERED | next |
| PUT | `/api/networks/{networkId}/snapshotRetentionPolicy` | `Networks.SetSnapshotRetentionPolicy` | COVERED | preview |
| PUT | `/api/networks/{networkId}/vulnerabilities/{cveId}/analyses/{os}` | `Vulnerabilities.PutAnalysis` | COVERED | published |
| PUT | `/api/networks/{networkId}/wan-circuits` | `WanCircuits.ReplaceAll` | COVERED | published |
| PUT | `/api/networks/{networkId}/wan-circuits/{wanCircuitName}` | `WanCircuits.Put` | COVERED | published |
| PUT | `/api/orgs/{orgId}/config/{property}` | `Properties.SetOrganization` | COVERED | preview |
| PUT | `/api/snapshots/{snapshotId}/aliases/{name}` | `Aliases.Put` | COVERED | published |
| PUT | `/api/users/{userId}/supported-orgs` | `Admin.SetSupportedOrganizations` | COVERED | preview |
