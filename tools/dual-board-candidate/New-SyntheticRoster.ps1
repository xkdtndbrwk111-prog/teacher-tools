# Pure fixture generator; no filesystem or network operations.
function New-HojaFieldRoster {
 $rows=@(for($i=0;$i -lt 25;$i++){
  @{id="field-fixture-$i";number=(3*($i+1));name=$(if($i%2){'가상학생나'}else{'가상학생가'});gender='none';excluded=$false}
 })
 return @{classId='field-class';className='시험 학급';roster=$rows}
}
