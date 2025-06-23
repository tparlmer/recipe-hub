# Current Recipe Schema

SQL Schema
Go Structs

Translate to SQL
Strategy: Core recipe basics, with HIGHLY CONFIGURABLE recipe form

Pseudocode:
Basic Recipe:
    Ingredients
    Instructions (numbered steps)

Rich Recipe:
    Text intro
    Notes
    Video
    Image
    Needed Utensils/Machinery
    Ingredients
        include substitutes
        include quantities
        include flags/tags (allergens?)
    Instructions

* Have assistant / tutorial help a user FILLOUT recipe to take it from basic to full-fledged

```go
type Recipe struct {
    Ingredients []Ingredient
    Instructions []Instruction
    Cooktime time.Time
    Notes []Note
    Description []Description
    Equipment []Equipment
}

```
