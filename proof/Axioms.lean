import LaravelGoLint

-- verify.sh reads what these print: each theorem may rest only on Lean's
-- standard axioms, so none of them is proved with sorry.
#print axioms LaravelGoLint.Path.sound
#print axioms LaravelGoLint.Path.complete
#print axioms LaravelGoLint.Path.agree
#print axioms LaravelGoLint.Column.soundName
#print axioms LaravelGoLint.Column.completeName
#print axioms LaravelGoLint.Column.soundWhere
#print axioms LaravelGoLint.Column.completeWhere
#print axioms LaravelGoLint.Call.panics_iff
#print axioms LaravelGoLint.Call.sound
#print axioms LaravelGoLint.Call.complete
#print axioms LaravelGoLint.Call.each_reported_fails
