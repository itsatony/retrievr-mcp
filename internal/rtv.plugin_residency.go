package internal

import "time"

// ---------------------------------------------------------------------------
// Source residency — ONE TABLE (v2.30.0).
//
// ⛔ OWNER RULING 2026-11-28 (binding, supersedes the 2026-10-19 operator ruling
// that Staan was EU): for search, LINKUP IS THE ONLY VALID EU OFFERING. Every
// other source is US (its provider is US-hosted) or unknown (anything else —
// including EU- or UK-based providers that are not in the platform's
// subprocessor list). Consumers decide EU-ness from Region alone
// (Region.IsEU()), so exactly one source passes an EU gate: linkup.
//
// Every plugin's Residency() reads its row here and nowhere else. A plugin
// that has no row reports RegionUnknown (residencyOf) — an unclassified source
// can never pass an EU gate. TestSourceResidency_* pin the table: every
// registered plugin has a row, and linkup is the ONLY RegionEU / IsEU() row.
// ---------------------------------------------------------------------------

// residencyVerifiedAt is the date the table below was last reviewed.
var residencyVerifiedAt = time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)

// sourceResidency is every built-in source's residency posture, keyed by id.
var sourceResidency = map[string]ResidencyTag{
	SourceADS:                {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Harvard CfA, US
	SourceArXiv:              {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // Cornell University, US
	SourceBioRxiv:            {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // CSHL, US
	SourceBluesky:            {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // Bluesky Social PBC, US
	SourceBrave:              {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Brave Software, US
	SourceCORE:               {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // Open University, UK; not in the subprocessor list
	SourceCourtListener:      {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Free Law Project, US
	SourceCrates:             {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Rust Foundation, US
	SourceCrossRef:           {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // Crossref; hosting not confirmed
	SourceDBLP:               {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // Schloss Dagstuhl, DE; not in the subprocessor list
	SourceDataCite:           {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // DataCite e.V., DE; not in the subprocessor list
	SourceDimensions:         {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Digital Science, US/AU
	SourceEPOOPS:             {Region: RegionUnknown, DPAStatus: DPASigned, LastVerifiedAt: residencyVerifiedAt},                                        // European Patent Office, Munich; not in the subprocessor list
	SourceEURLex:             {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // EU Publications Office, LU; not in the subprocessor list
	SourceEuropePMC:          {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // EMBL-EBI, Hinxton UK; no processing statement on file
	SourceEuropeana:          {Region: RegionUnknown, DPAStatus: DPASigned, LastVerifiedAt: residencyVerifiedAt},                                        // Europeana Foundation, NL; not in the subprocessor list
	SourceExa:                {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Exa Labs, US
	SourceFirecrawl:          {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Firecrawl, US
	SourceGDELT:              {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // GDELT Project, US
	SourceGitHub:             {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // GitHub / Microsoft, US
	SourceGooglePatents:      {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Google, US
	SourceGooglePlaces:       {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Google, US
	SourceHERE:               {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // HERE Global B.V., NL; not in the subprocessor list
	SourceHackerNews:         {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Y Combinator / Algolia, US
	SourceHuggingFace:        {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Hugging Face, US
	SourceIAScholar:          {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Internet Archive, US
	SourceITunes:             {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Apple, US
	SourceKGAPI:              {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Google, US
	SourceKagi:               {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Kagi Inc., US
	SourceLens:               {Region: RegionUnknown, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                  // Cambia, Australia
	SourceLinkup:             {Region: RegionEU, DPAStatus: DPASigned, SubprocessorURL: linkupSubprocessorURL, LastVerifiedAt: residencyVerifiedAt},     // Linkup SAS, France; signed DPA; the one EU search source (AVV Anlage 3)
	SourceListenNotes:        {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Listen Notes Inc., US
	SourceMastodon:           {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // any Mastodon instance; the operator-configured instance region is not a residency promise
	SourceMojeek:             {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // Mojeek Ltd, UK; not in the subprocessor list
	SourceNPM:                {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // npm / GitHub, US
	SourceNewsAPI:            {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // NewsAPI.org, US-hosted
	SourceNominatim:          {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // OSM Foundation, UK; not in the subprocessor list
	SourceORCID:              {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // ORCID Inc., US
	SourceOSMOverpass:        {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // overpass-api.de; not in the subprocessor list
	SourceOpenAIRE:           {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // Athena RIC, GR; not in the subprocessor list
	SourceOpenAlex:           {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // OurResearch, US
	SourcePerplexity:         {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Perplexity AI, US
	SourcePhoton:             {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // Komoot public endpoint; not in the subprocessor list
	SourcePkgGoDev:           {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Google, US
	SourcePubMed:             {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // NLM / NIH, US
	SourcePyPI:               {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Python Software Foundation, US
	SourceReddit:             {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Reddit Inc., US
	SourceS2:                 {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // Allen Institute for AI, US
	SourceScrapingdogYouTube: {Region: RegionUS, DPAStatus: DPAUnknown, LastVerifiedAt: residencyVerifiedAt},                                            // Scrapingdog relay of YouTube (Google, US)
	SourceSerpAPI:            {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // SerpApi LLC, US
	SourceSerpAPINews:        {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // SerpApi LLC, US
	SourceStaan:              {Region: RegionUnknown, DPAStatus: DPASigned, SubprocessorURL: staanSubprocessorURL, LastVerifiedAt: residencyVerifiedAt}, // Staan, FR; not in the subprocessor list (owner ruling 2026-11-28 supersedes the 2026-10-19 EU ruling)
	SourceStackExchange:      {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Stack Exchange Inc., US
	SourceTomTom:             {Region: RegionUnknown, DPAStatus: DPASigned, LastVerifiedAt: residencyVerifiedAt},                                        // TomTom, NL; not in the search subprocessor list
	SourceUnpaywall:          {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // OurResearch, US
	SourceWayback:            {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Internet Archive, US
	SourceWikidata:           {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // Wikimedia Foundation, US
	SourceWikimedia:          {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // Wikimedia Foundation, US
	SourceWikipedia:          {Region: RegionUS, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                      // Wikimedia Foundation, US
	SourceWolframAlpha:       {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Wolfram Research, US
	SourceYouTube:            {Region: RegionUS, DPAStatus: DPACoveredBySCC, LastVerifiedAt: residencyVerifiedAt},                                       // Google, US
	SourceZenodo:             {Region: RegionUnknown, DPAStatus: DPANotApplicable, LastVerifiedAt: residencyVerifiedAt},                                 // CERN, Geneva; not in the subprocessor list
}

// residencyOf returns the source's row; an id with no row is RegionUnknown.
func residencyOf(id string) ResidencyTag {
	if tag, ok := sourceResidency[id]; ok {
		return tag
	}
	return ResidencyTag{Region: RegionUnknown, DPAStatus: DPAUnknown}
}

// Residency methods for the plugins that have no file-local one.

// Residency reports the source's row in sourceResidency.
func (*ADSPlugin) Residency() ResidencyTag { return residencyOf(SourceADS) }

// Residency reports the source's row in sourceResidency.
func (*ArXivPlugin) Residency() ResidencyTag { return residencyOf(SourceArXiv) }

// Residency reports the source's row in sourceResidency.
func (*BioRxivPlugin) Residency() ResidencyTag { return residencyOf(SourceBioRxiv) }

// Residency reports the source's row in sourceResidency.
func (*COREPlugin) Residency() ResidencyTag { return residencyOf(SourceCORE) }

// Residency reports the source's row in sourceResidency.
func (*CourtListenerPlugin) Residency() ResidencyTag { return residencyOf(SourceCourtListener) }

// Residency reports the source's row in sourceResidency.
func (*CratesPlugin) Residency() ResidencyTag { return residencyOf(SourceCrates) }

// Residency reports the source's row in sourceResidency.
func (*CrossRefPlugin) Residency() ResidencyTag { return residencyOf(SourceCrossRef) }

// Residency reports the source's row in sourceResidency.
func (*DBLPPlugin) Residency() ResidencyTag { return residencyOf(SourceDBLP) }

// Residency reports the source's row in sourceResidency.
func (*DataCitePlugin) Residency() ResidencyTag { return residencyOf(SourceDataCite) }

// Residency reports the source's row in sourceResidency.
func (*DimensionsPlugin) Residency() ResidencyTag { return residencyOf(SourceDimensions) }

// Residency reports the source's row in sourceResidency.
func (*EPOOPSPlugin) Residency() ResidencyTag { return residencyOf(SourceEPOOPS) }

// Residency reports the source's row in sourceResidency.
func (*EURLexPlugin) Residency() ResidencyTag { return residencyOf(SourceEURLex) }

// Residency reports the source's row in sourceResidency.
func (*EuropePMCPlugin) Residency() ResidencyTag { return residencyOf(SourceEuropePMC) }

// Residency reports the source's row in sourceResidency.
func (*GDELTPlugin) Residency() ResidencyTag { return residencyOf(SourceGDELT) }

// Residency reports the source's row in sourceResidency.
func (*GooglePatentsPlugin) Residency() ResidencyTag { return residencyOf(SourceGooglePatents) }

// Residency reports the source's row in sourceResidency.
func (*GooglePlacesPlugin) Residency() ResidencyTag { return residencyOf(SourceGooglePlaces) }

// Residency reports the source's row in sourceResidency.
func (*HEREPlugin) Residency() ResidencyTag { return residencyOf(SourceHERE) }

// Residency reports the source's row in sourceResidency.
func (*HackerNewsPlugin) Residency() ResidencyTag { return residencyOf(SourceHackerNews) }

// Residency reports the source's row in sourceResidency.
func (*HuggingFacePlugin) Residency() ResidencyTag { return residencyOf(SourceHuggingFace) }

// Residency reports the source's row in sourceResidency.
func (*IAScholarPlugin) Residency() ResidencyTag { return residencyOf(SourceIAScholar) }

// Residency reports the source's row in sourceResidency.
func (*ITunesPlugin) Residency() ResidencyTag { return residencyOf(SourceITunes) }

// Residency reports the source's row in sourceResidency.
func (*KGAPIPlugin) Residency() ResidencyTag { return residencyOf(SourceKGAPI) }

// Residency reports the source's row in sourceResidency.
func (*KagiPlugin) Residency() ResidencyTag { return residencyOf(SourceKagi) }

// Residency reports the source's row in sourceResidency.
func (*LensPlugin) Residency() ResidencyTag { return residencyOf(SourceLens) }

// Residency reports the source's row in sourceResidency.
func (*ListenNotesPlugin) Residency() ResidencyTag { return residencyOf(SourceListenNotes) }

// Residency reports the source's row in sourceResidency.
func (*MojeekPlugin) Residency() ResidencyTag { return residencyOf(SourceMojeek) }

// Residency reports the source's row in sourceResidency.
func (*NPMPlugin) Residency() ResidencyTag { return residencyOf(SourceNPM) }

// Residency reports the source's row in sourceResidency.
func (*NewsAPIPlugin) Residency() ResidencyTag { return residencyOf(SourceNewsAPI) }

// Residency reports the source's row in sourceResidency.
func (*ORCIDPlugin) Residency() ResidencyTag { return residencyOf(SourceORCID) }

// Residency reports the source's row in sourceResidency.
func (*OSMOverpassPlugin) Residency() ResidencyTag { return residencyOf(SourceOSMOverpass) }

// Residency reports the source's row in sourceResidency.
func (*OpenAIREPlugin) Residency() ResidencyTag { return residencyOf(SourceOpenAIRE) }

// Residency reports the source's row in sourceResidency.
func (*OpenAlexPlugin) Residency() ResidencyTag { return residencyOf(SourceOpenAlex) }

// Residency reports the source's row in sourceResidency.
func (*PkgGoDevPlugin) Residency() ResidencyTag { return residencyOf(SourcePkgGoDev) }

// Residency reports the source's row in sourceResidency.
func (*PubMedPlugin) Residency() ResidencyTag { return residencyOf(SourcePubMed) }

// Residency reports the source's row in sourceResidency.
func (*PyPIPlugin) Residency() ResidencyTag { return residencyOf(SourcePyPI) }

// Residency reports the source's row in sourceResidency.
func (*S2Plugin) Residency() ResidencyTag { return residencyOf(SourceS2) }

// Residency reports the source's row in sourceResidency.
func (*SerpAPINewsPlugin) Residency() ResidencyTag { return residencyOf(SourceSerpAPINews) }

// Residency reports the source's row in sourceResidency.
func (*SerpAPIPlugin) Residency() ResidencyTag { return residencyOf(SourceSerpAPI) }

// Residency reports the source's row in sourceResidency.
func (*StackExchangePlugin) Residency() ResidencyTag { return residencyOf(SourceStackExchange) }

// Residency reports the source's row in sourceResidency.
func (*WaybackPlugin) Residency() ResidencyTag { return residencyOf(SourceWayback) }

// Residency reports the source's row in sourceResidency.
func (*WikidataPlugin) Residency() ResidencyTag { return residencyOf(SourceWikidata) }

// Residency reports the source's row in sourceResidency.
func (*WolframAlphaPlugin) Residency() ResidencyTag { return residencyOf(SourceWolframAlpha) }

// Residency reports the source's row in sourceResidency.
func (*ZenodoPlugin) Residency() ResidencyTag { return residencyOf(SourceZenodo) }
