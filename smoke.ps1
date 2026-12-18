# Use a fresh account on every run. Keep the same Cookie jar for all 6 requests.
$ErrorActionPreference = 'Stop'
$api = 'http://127.0.0.1:8088/api/user'
$session = New-Object Microsoft.PowerShell.Commands.WebRequestSession
$number = '99' + (Get-Random -Minimum 100000000 -Maximum 1000000000)
$json = @{studentNo=$number; password='Forum_demo_123'} | ConvertTo-Json
function Test-ForumRequest($method, $route, $body, $expectedCode) {
    $options = @{Uri="$api/$route"; Method=$method; WebSession=$session; TimeoutSec=10}
    if ($body) { $options.Body=$body; $options.ContentType='application/json' }
    $reply = Invoke-RestMethod @options
    if ($expectedCode -eq 0) {
        if (!$reply.success) { throw "Failed $method $route - $($reply.message)" }
        if ($route -ne 'logout' -and ($reply.data.studentNo -ne $number -or $reply.data.level -ne 1)) {
            throw "Unexpected user: $route"
        }
    } elseif ($reply.success -or $reply.code -ne $expectedCode) {
        throw "Expected code $expectedCode from $route"
    }
    Write-Host "PASS  $method /user/$route   success=$($reply.success) code=$($reply.code)"
}
Write-Host "Test studentNo: $number"
Test-ForumRequest POST register $json 0
Test-ForumRequest GET status $null 0
Test-ForumRequest DELETE logout $null 0
Test-ForumRequest GET status $null 6
Test-ForumRequest POST login $json 0
Test-ForumRequest GET status $null 0
