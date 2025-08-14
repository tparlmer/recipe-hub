# Experiment: [Experiment Name]

---
**Date**: YYYY-MM-DD  
**Prototype**: [Link to prototype]  
**Experimenter**: @username  
**Duration**: X hours/days  
---

## Hypothesis

_What do we believe will happen? What are we testing?_

Example: "If we implement fuzzy matching with a confidence threshold of 0.7, then 90% of common ingredient typos will be correctly matched without increasing false positives above 5%."

## Method

### Setup
1. Step 1
2. Step 2
3. Step 3

### Variables
- **Independent Variable**: What we're changing
- **Dependent Variable**: What we're measuring
- **Control Variables**: What we're keeping constant

### Measurements
- Metric 1: How measured
- Metric 2: How measured
- Metric 3: How measured

## Execution

### Test Data
```
Description of test data used
```

### Code Changes
```go
// Key code for the experiment
```

### Process
1. What we did first
2. What we did next
3. How we validated

## Results

### Quantitative Results
| Metric | Before | After | Change | Target Met? |
|--------|--------|-------|--------|-------------|
| Metric 1 | X | Y | +Z% | ✅/❌ |
| Metric 2 | A | B | +C% | ✅/❌ |

### Qualitative Observations
- Observation 1
- Observation 2
- Unexpected finding

### Examples
```
# Success Case
Input: "2 cups chickn breast"
Output: Matched to "chicken breast" with 0.9 confidence

# Failure Case
Input: "1 lb hmbrgr"
Output: No match found (expected: "hamburger")
```

## Analysis

### What Worked
- Success 1: Why it worked
- Success 2: Why it worked

### What Didn't Work
- Failure 1: Root cause
- Failure 2: Root cause

### Edge Cases Discovered
1. Edge case 1: How we'll handle it
2. Edge case 2: How we'll handle it

## Conclusions

### Primary Finding
_One sentence summary of the main result_

### Recommendations
1. **Proceed with approach**: Yes/No/Modified
2. **Key changes needed**: List
3. **Additional experiments needed**: List

### Impact on Design
- Architecture impact
- Performance impact
- User experience impact

## Next Steps

- [ ] Action item 1
- [ ] Action item 2
- [ ] Action item 3

## References

### Related Experiments
- [Previous Experiment](link)
- [Follow-up Experiment](link)

### Code Artifacts
- [Branch/Commit](link)
- [Test Files](link)

### Resources Consulted
- [Paper/Article](link)
- [Similar Implementation](link)