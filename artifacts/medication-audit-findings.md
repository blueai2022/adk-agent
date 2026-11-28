## Output

Answer for every medication the applicant mentioned, including those that are explained. If no
medication is mentioned, reply with an empty list. Reply with one entry per medication:

```json
{
  "medications": [
    {"medication": "metformin", "explained": true, "treats_trivial_mostly": false, "reason": "..."},
    {"medication": "ibuprofen", "explained": false, "treats_trivial_mostly": true, "reason": "..."}
  ]
}
```

- `medication`: the medication as the applicant named it, with obvious typos corrected.
- `explained`: `true` when a condition accounts for the medication: one in `medical_factors`, or
  one the applicant disclosed anywhere in the chat. `false` otherwise.
- `treats_trivial_mostly`: `true` when the medication is known to mostly treat common trivial
  conditions, such as a cold, seasonal allergy, a headache, or a minor injury.
- `reason`: one or two sentences on the condition the medication treats and why it is or is not
  explained.

Do not skip a medication you are unsure about: answer it, and say why in `reason`.

### Example

Input `medical_factors`: `{"E11.9": "type 2 diabetes"}`; the chat mentions metformin, a daily
blood pressure pill with no stated reason, and an antihistamine for hay fever.

```json
{
  "medications": [
    {"medication": "metformin", "explained": true, "treats_trivial_mostly": false, "reason": "Treats type 2 diabetes, which is in medical_factors."},
    {"medication": "blood pressure pill", "explained": false, "treats_trivial_mostly": false, "reason": "Treats hypertension, which is neither detected nor disclosed in the chat."},
    {"medication": "antihistamine", "explained": false, "treats_trivial_mostly": true, "reason": "Treats seasonal allergy, a trivial condition."}
  ]
}
```
