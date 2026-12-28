<?php
// Sums up a text file with the AI you already have, through the ai-porter on this computer: php sum-up.php notes.txt
// For a program of your own, change APP, ABOUT and the question at the end.
declare(strict_types=1);

const APP = 'Sum up';
const ABOUT = 'Sums up a text file';

function fail(string $message, string $fix = ''): never
{
    fwrite(STDERR, trim("$message\n$fix") . "\n");
    exit(1);
}

/** Calls ai-porter and gives back what it says, one JSON object after the other, as they come. */
function porter(string $method, string $path, ?array $body = null, string $token = ''): Generator
{
    $folder = getenv('AI_PORTER_HOME') ?: (getenv('HOME') ?: getenv('USERPROFILE')) . '/.ai-porter';
    $port = json_decode((string) @file_get_contents("$folder/daemon.json"))->port ?? fail('ai-porter is not running.', 'Start it, then try again.');
    $answer = @fopen("http://127.0.0.1:$port/v1/$path", 'r', false, stream_context_create(['http' => [
        'method' => $method,
        'header' => ['Content-Type: application/json', ...($token ? ["Authorization: Bearer $token"] : [])],
        'content' => $body ? json_encode($body, JSON_THROW_ON_ERROR) : '',
        'ignore_errors' => true, // Errors come as JSON too.
        'timeout' => 4 * 3600,   // An answer may take its time.
    ]])) ?: fail('ai-porter is not running.', 'Start it, then try again.');
    while (($line = fgets($answer)) !== false) {
        $said = json_decode($line);
        isset($said->type) || isset($said->status) || fail("What answers on port $port is not ai-porter.", 'Start ai-porter, then try again.');
        yield $said;
    }
}

/** Asks the person, once, whether this program may use their AI. Gives back the token, and keeps it where only they can read it. */
function connect(string $file): string
{
    $link = porter('POST', 'connect', ['app' => APP, 'about' => ABOUT])->current();
    isset($link->check) || fail($link->message ?? 'ai-porter did not answer.', $link->fix ?? 'Try again.');
    $where = $link->opened ? 'Say yes on the page that just opened.' : "Open $link->open in your browser and say yes.";
    fwrite(STDERR, "$where It shows the same four letters: $link->check\n");
    do {
        $said = porter('GET', "connect/$link->id?wait=25")->current();
    } while (($said->status ?? '') === 'waiting');
    isset($said->token) || fail($said->message ?? 'You said no.', $said->fix ?? 'Run this again if you change your mind.');
    umask(0077);
    is_dir(dirname($file)) || mkdir(dirname($file), recursive: true);
    file_put_contents($file, $said->token);
    return $said->token;
}

is_file($argv[1] ?? '') || fail('Give me a text file: php sum-up.php notes.txt');
$text = file_get_contents($argv[1]);
preg_match('//u', $text) || fail('This is not a text file in UTF-8.', 'Save it as UTF-8, then try again.');

$settings = PHP_OS_FAMILY === 'Windows' ? getenv('APPDATA') : (getenv('XDG_CONFIG_HOME') ?: getenv('HOME') . '/.config');
$file = "$settings/" . APP . '/ai-porter.token';
$token = is_file($file) ? file_get_contents($file) : connect($file);
$question = ['system' => 'Sum up the text in a few sentences, in the language it is written in.', 'text' => $text, 'stream' => true];

for ($shown = ''; ;) {
    foreach (porter('POST', 'ask', $question, $token) as $event) {
        if ($event->type === 'text') {
            echo $event->text;
            $shown .= $event->text;
        } elseif ($event->type === 'done') {
            // Some AIs give the whole answer at once; and should it differ from the words so far, this is the one that counts.
            echo trim($shown) === trim($event->text) ? '' : ($shown === '' ? '' : "\n\n") . $event->text, "\n";
            exit;
        } elseif ($event->type === 'error' && $event->code === 'not_linked') {
            $token = connect($file); // It was unlinked since. Connect and ask again.
            continue 2;
        } elseif ($event->type === 'error') {
            fail($event->message, $event->fix);
        }
    }
    fail('ai-porter stopped before the answer was finished.', 'Try again.');
}
