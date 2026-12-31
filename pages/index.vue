<template>
  <div class="w-full flex flex-col items-center">
    <hero />
    <how />
    <badges />
    <available-on />
    <opensource-and-free />
    <integrate />
    <Stats
      :totalServed="natriconStats?.totalServed"
      :uniqueServed="natriconStats?.uniqueServed"
      :uniqueClientsServed="natriconStats?.uniqueClientsServed"
      :serviceCount="natriconStats?.serviceCount"
    />
  </div>
</template>
<script setup>
import Hero from "~/components/Hero.vue";
import How from "~/components/How.vue";
import Badges from "~/components/Badges.vue";
import AvailableOn from "~/components/AvailableOn.vue";
import OpensourceAndFree from "~/components/OpensourceAndFree.vue";
import Integrate from "~/components/Integrate.vue";
import Stats from "~/components/Stats.vue";

function abbreviateNumber(value) {
  var newValue = value;
  if (value >= 1000) {
    var suffixes = ["", "K", "M", "B", "T"];
    var suffixNum = Math.floor(("" + value).length / 3);
    var shortValue = "";
    for (var precision = 3; precision >= 1; precision--) {
      shortValue = parseFloat(
        (suffixNum != 0
          ? value / Math.pow(1000, suffixNum)
          : value
        ).toPrecision(precision)
      );
      var dotLessShortValue = (shortValue + "").replace(
        /[^a-zA-Z 0-9]+/g,
        ""
      );
      if (dotLessShortValue.length <= 3) {
        break;
      }
    }
    if (shortValue % 1 != 0)
      shortValue = shortValue.toLocaleString("en-US", {
        maximumFractionDigits: 2,
        minimumFractionDigits: 0
      });
    newValue = shortValue + suffixes[suffixNum];
  }
  return newValue;
}

const { data: natriconStats } = await useAsyncData("stats", async () => {
  const res = await $fetch("https://natricon.com/api/v1/nano/stats");
  return {
    totalServed: abbreviateNumber(res.total_served),
    uniqueServed: abbreviateNumber(res.unique_served),
    uniqueClientsServed: abbreviateNumber(res.unique_clients_served),
    serviceCount: abbreviateNumber(Object.keys(res.services).length)
  };
});

usePageMeta({
  title: "natricon | meet your nano address",
  description:
    "a friendly, familiar face for your nano address. available on natrium & nanocrawler",
  image: "https://natricon.com/images/previews/preview-home.png",
  url: "https://natricon.com"
});
</script>
