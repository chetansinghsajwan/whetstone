<script lang="ts">
import { client, type RunSummary } from "./client";
import { formatCost, formatPassed } from "./format";
import { clearToken, loadToken, saveToken } from "./token";

let runs = $state<RunSummary[] | null>(null);
let error = $state("");
let signedIn = $state(loadToken() !== "");
let draft = $state("");

async function load() {
  error = "";
  const { data, error: failure, response } = await client.GET("/runs");
  if (response.status === 401) {
    clearToken();
    signedIn = false;
    error = "The token was refused. Enter it again.";
  } else if (data) {
    runs = data;
  } else {
    error = failure ? "The server refused the request." : "Could not reach the server.";
  }
}

function signIn(event: SubmitEvent) {
  event.preventDefault();
  saveToken(draft.trim());
  draft = "";
  signedIn = true;
}

$effect(() => {
  if (!signedIn) return;
  load().catch(() => {
    error = "Could not reach the server.";
  });
});
</script>

<main>
  <h1>whetstone</h1>
  <h2>Runs</h2>

  {#if !signedIn}
    <form onsubmit={signIn}>
      <label for="token">Token</label>
      <input id="token" type="password" bind:value={draft} autocomplete="off" required />
      <button type="submit">Sign in</button>
    </form>
    {#if error}
      <p class="error">{error}</p>
    {/if}
  {:else if error}
    <p class="error">{error}</p>
  {:else if runs === null}
    <p class="muted">Loading</p>
  {:else if runs.length === 0}
    <p class="muted">No runs yet. Run <code>whetstone run</code>, then <code>whetstone push</code>.</p>
  {:else}
    <table>
      <thead>
        <tr>
          <th>Started</th>
          <th>Commit</th>
          <th>Model</th>
          <th>Repeats</th>
          <th>Passed</th>
          <th>Cost</th>
        </tr>
      </thead>
      <tbody>
        {#each runs as run (run.id)}
          <tr>
            <td>{new Date(run.startedAt).toLocaleString()}</td>
            <td><code>{run.gitCommit.slice(0, 8)}</code>{run.gitDirty ? " (dirty)" : ""}</td>
            <td>{run.model}</td>
            <td>{run.repeats}</td>
            <td class={run.passedCount === run.caseRunCount ? "pass" : "fail"}>{formatPassed(run)}</td>
            <td>{formatCost(run)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  {/if}
</main>

<style>
  main {
    max-width: 64rem;
    margin: 0 auto;
    padding: 1.5rem 1rem;
  }

  h1 {
    margin: 0;
    font-size: 1.25rem;
  }

  h2 {
    margin: 1.5rem 0 0.75rem;
    font-size: 1rem;
    color: var(--muted);
  }

  form {
    display: flex;
    gap: 0.5rem;
    align-items: center;
  }

  input {
    flex: 1;
    max-width: 24rem;
    padding: 0.375rem 0.5rem;
    font: inherit;
  }

  table {
    width: 100%;
    border-collapse: collapse;
  }

  th,
  td {
    padding: 0.5rem 0.75rem;
    text-align: left;
    border-bottom: 1px solid var(--line);
  }

  th {
    color: var(--muted);
    font-weight: 500;
  }

  .pass {
    color: var(--pass);
  }

  .fail,
  .error {
    color: var(--fail);
  }

  .muted {
    color: var(--muted);
  }
</style>
