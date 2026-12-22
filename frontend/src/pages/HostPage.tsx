import { useParams } from "@solidjs/router";
import { createSignal, onMount } from "solid-js";

import { apiGetHost } from "../functions/api";

import HostCard from "../components/HostPage/HostCard";
import HistCard from "../components/HostPage/HistCard";
import { emptyHost, Host } from "../functions/exports";

function HostPage() {

  const [currentHost, setCurrentHost] = createSignal<Host>(emptyHost);

  const params = useParams();
  onMount(async () => {
    if (!params.id) return;
    const host = await apiGetHost(params.id);

    setCurrentHost(host);
  });

  return (
    <>
    <div class="row">
      <div class="col-md">
        <HostCard host={currentHost()}></HostCard>
      </div>
    </div>
    <div class="row mt-4">
      <div class="col-md">
        <HistCard mac={currentHost().Mac}></HistCard>
      </div>
    </div>
    </>
  )
}

export default HostPage