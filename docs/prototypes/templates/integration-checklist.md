# Integration Checklist: [Feature Name]

---
**Prototype**: [Link to prototype]  
**Target Release**: vX.Y.Z  
**Integration Lead**: @username  
**Status**: 🔴 Not Started | 🟡 In Progress | 🟢 Complete  
---

## Pre-Integration Review

### Prototype Validation
- [ ] All success criteria met
- [ ] Performance benchmarks passed
- [ ] Security review completed
- [ ] Accessibility standards met
- [ ] Mobile experience validated

### Documentation
- [ ] Architecture documented
- [ ] API contracts defined
- [ ] Database migrations prepared
- [ ] Runbook created
- [ ] User documentation drafted

### Code Quality
- [ ] Code review completed
- [ ] Test coverage >80%
- [ ] No critical TODOs remaining
- [ ] Linting passes
- [ ] Dependencies audited

## Integration Planning

### Dependencies
- [ ] **Dependency 1**: Status
- [ ] **Dependency 2**: Status
- [ ] **Dependency 3**: Status

### Breaking Changes
- [ ] None identified OR
- [ ] Breaking change 1: Migration plan
- [ ] Breaking change 2: Migration plan

### Feature Flags
```yaml
flags:
  - name: feature.name.enabled
    default: false
    description: Master switch for feature
  
  - name: feature.name.percentage
    default: 0
    description: Percentage rollout
```

### Database Changes
```sql
-- Migration up
CREATE TABLE ...

-- Migration down
DROP TABLE ...
```

## Integration Steps

### Phase 1: Code Migration
- [ ] Create feature branch from main
- [ ] Port code from prototype
- [ ] Update imports and dependencies
- [ ] Integrate with existing services
- [ ] Update configuration

### Phase 2: Testing
- [ ] Unit tests ported and passing
- [ ] Integration tests written
- [ ] E2E tests added
- [ ] Performance tests run
- [ ] Load tests completed

### Phase 3: Infrastructure
- [ ] Database migrations tested
- [ ] Monitoring added
- [ ] Alerts configured
- [ ] Logging implemented
- [ ] Metrics instrumented

### Phase 4: Rollout
- [ ] Deploy to staging
- [ ] Staging validation complete
- [ ] Deploy to production (0%)
- [ ] Canary rollout (5%)
- [ ] Progressive rollout (25%, 50%, 100%)

## Validation

### Functional Testing
- [ ] Feature works as in prototype
- [ ] No regression in existing features
- [ ] Edge cases handled
- [ ] Error states graceful

### Performance Testing
| Metric | Target | Staging | Production |
|--------|--------|---------|------------|
| p50 latency | <100ms | - | - |
| p99 latency | <500ms | - | - |
| Error rate | <0.1% | - | - |

### User Acceptance
- [ ] Internal team testing
- [ ] Beta user feedback
- [ ] A/B test results positive
- [ ] Support team trained

## Rollback Plan

### Triggers for Rollback
- Error rate >1%
- p99 latency >1s
- Critical bug discovered
- Data corruption detected

### Rollback Steps
1. Disable feature flag
2. Revert deployment if needed
3. Run rollback migrations
4. Notify stakeholders
5. Post-mortem scheduled

### Data Recovery
- Backup location: 
- Recovery procedure:
- Recovery time objective: 

## Post-Integration

### Monitoring Dashboard
- [ ] Dashboard created
- [ ] Key metrics visible
- [ ] Alerts tested
- Link: 

### Documentation Updates
- [ ] API docs updated
- [ ] Architecture diagrams updated
- [ ] Runbook published
- [ ] Changelog updated

### Knowledge Transfer
- [ ] Team presentation given
- [ ] Code walkthrough recorded
- [ ] Support docs created
- [ ] FAQ compiled

## Signoffs

### Technical Approval
- [ ] **Engineering Lead**: @username - Date
- [ ] **Security**: @username - Date
- [ ] **Infrastructure**: @username - Date

### Business Approval
- [ ] **Product Manager**: @username - Date
- [ ] **QA Lead**: @username - Date
- [ ] **Support Lead**: @username - Date

## Lessons Learned

### What Went Well
1. 
2. 

### What Could Be Improved
1. 
2. 

### Process Improvements
1. 
2. 

## References

- [Prototype Documentation](link)
- [Architecture Decision Record](link)
- [Original Specification](link)
- [Test Results](link)