// 記録する関数: issuehub の中核 (core/) に書き直した関数。ファイル → 関数の名前。
// テストが直接呼んだ呼び出しだけを記録する (関数の中から呼んだ呼び出しは記録しない)。
export const TARGETS = {
  'record-id.mjs': ['isId', 'isProvisional', 'prefixOf', 'idNumber', 'compareIds', 'createdKey', 'compareRecords'],
  'lineage.mjs': ['parseLineage', 'validateLineage', 'deriveGenerated', 'writeLineage'],
  'plan-progress.mjs': [
    'splitTableRow', 'fencedLineIndexes', 'parsePlan', 'lineageTargets', 'validateDecisions', 'parseLedger', 'parseHoldTrigger',
    'holdTriggerError', 'validatePlanRefs', 'validateLedgerRefs', 'validateLedger', 'validateProgress', 'mergeChildren', 'mergedInto',
    'isClosedPlan', 'resolveMerge', 'isClosedHeader', 'ledgerRefOf', 'effectiveCheckState', 'deriveStatus', 'writeMergeRefs',
    'parseIssueFile', 'parseIssueResolution', 'parseIssuePendingCheck', 'issueRefIndex', 'lineDescendants', 'lineIndex',
    'validatePlanLines', 'lineRootOf', 'deriveIssueState', 'validateIssues', 'writeIssueStates', 'writeFlowIssueStates', 'reviewIndex',
    'validatePlanHeader', 'escCell', 'setTableCell', 'setHeaderField', 'writeHeaderStatus',
  ],
  'flows.mjs': [
    'parseFlow', 'flowMergedInto', 'flowSplitInto', 'flowSuccessors', 'withdrawnConditions', 'allIssuesRefused', 'isPrConfirmed',
    'flowPlans', 'flowIndex', 'codeRowOwners', 'flowRecoveries', 'validateFlows', 'validateFlowCoverage', 'pendingRecoveryPlans',
    'validateRecoveryMix', 'conditionProgress', 'flowWaits', 'deriveFlowState', 'writeFlowStates', 'issueStateFromFlow',
  ],
  'verify-steps.mjs': [
    'partialDoneProblem', 'parseStepSections', 'sectionMap', 'validatePlanSteps', 'validateLedgerSteps', 'promotePlanSteps', 'promoteLedgerSteps',
  ],
  'verify-assets.mjs': ['brokenBareUrls', 'validatePlanAssets', 'validateLedgerAssets'],
  'review-draft.mjs': ['parseVerdict', 'parseRequest', 'targetVersionOf', 'validateTargetVersions'],
  'lifeline.mjs': ['minuteOf', 'jstMinute', 'reviewKind', 'lifelinePullNumbers', 'plansStage', 'reviewWaitOf', 'orderWaits', 'plansWaits', 'issueEvents', 'returnCount'],
  'line.mjs': ['lineCore', 'lineContext', 'flowBoard', 'issueLifelines', 'waitingSummary', 'resolveLines'],
  'search.mjs': ['sections'],
  'fences.mjs': ['fenceMarks'],
  'outputs-sync.mjs': ['build'],
}

// 流すテスト: 書き直した関数のテスト (lib/__tests__ の名前)。
export const TESTS = [
  'lineage', 'plan-progress', 'flows', 'flow-model', 'flow-coverage', 'flow-confirm', 'outputs-sync', 'verify-steps',
  'verify-assets', 'review-draft', 'lifeline', 'line', 'documents',
]

// 境界: この関数の中から呼んだ呼び出しは記録しない (ファイルの読み込み・新しい記録の本文の組み立て・移行。
// issuehub に持ち込まない処理か、PR 1 で書き直していない処理)。
export const BARRIERS = {
  'outputs-sync.mjs': ['loadKind', 'loadPlans', 'loadLedger', 'loadIssues', 'loadFlows', 'loadReviews', 'loadAudits', 'loadAll'],
  'flows.mjs': ['flowFileText'],
  'plan-progress.mjs': ['issueFileText'],
  'lineage.mjs': ['lineageBlock'],
  'flows-migrate.mjs': ['planMigration', 'applyPlan', 'rehearse'],
}
