---
title: The directory
description: What the directory of models, makers, services, apps, hardware, datasets and papers lists, what gets in, and how each entry is checked.
part: delivery
order: 40.4
---

The directory is the part of the **Catalog** people browse. It answers two questions: *what exists?* and *where can I use it?* It is open to everything in music and audio AI, whether or not Music Intelligence has tested it.

Being listed is not a recommendation, and it is not a result. Only [benchmarks](/spec/suite) produce ratings.

## What it lists

| Directory | What an entry is | Where its facts go |
| --- | --- | --- |
| **Models** | A trained model or a library: released, announced or research only | [Catalog profiles](/spec/catalog) |
| **Makers** | A company, lab or community behind the models, or a service built around them | Its page, with all its models |
| **Services** | An online service that offers models, used in a browser or through an API | Its page, with the models it offers and their prices |
| **Apps** | Software you install, including DAW plugins | Its page, with the models it runs |
| **Hardware** | A physical instrument, pedal or other music gear with trained models in it | Its page, with what its AI does and where it runs |
| **Datasets** | A collection of music, audio, notes or ratings that models are trained or tested on | Its page, with where its music comes from and the models trained on it |
| **Papers** | Research on music or audio AI | Its page, with what its authors found and the entries it is about |

The question that sorts a product is **how you get it**: you open a service, install an app and plug in a device. One product can have more than one entry when it comes in more than one form. A pedal and its plugin are two entries, linked to each other.

A model is kept apart from the places that offer it. If a product has a model of its own, the model gets an entry under Models when it is named and documented, and the product's entry points to it.

## What gets in

An entry belongs in the directory when:

- **music or sound is at the heart of it**: it makes, edits or understands music or audio;
- **a trained model does that work**, or it is a library, product or dataset made for running, building or testing such models;
- **a source documents it**, preferably the maker's own page, manual, paper or code. A bare claim of "AI" is not enough.

Nobody can pay to be listed, listed higher or left out. Some links to services are affiliate or referral links, as the site's footer says. They never change what is listed, tested or scored.

Discontinued models and offers that ended are marked as such rather than deleted, because old results and links still point to them.

## Services

A service here is something you use online, without installing it. It is one or more of these:

| Kind | Meaning |
| --- | --- |
| **Maker's own** | The model maker's own website, apps, API or MCP server |
| **Platform** | Hosts and runs models from many makers through an API |
| **Aggregator** | One app or API in front of several makers' models |
| **Creative app** | An online app for making music, built on other makers' models |

### How sure an offer is

A service, app or device lists the catalog models it offers. Each offer says how it is known:

| Level | Meaning |
| --- | --- |
| **Tested** | Music Intelligence generates this model through this service for its benchmarks |
| **Documented** | The service's own pages name this exact model and version |
| **Advertised** | The service claims the model, but gives no version that can be matched, or how it reaches the model is unclear |
| **Removed** | No longer offered |

*Tested* is never written by hand: it follows from the [registry](/spec/systems-and-access#the-registry). It says that the service worked, not that the model is good.

Prices are recorded as the service states them, in its own unit, with the source and the day they were checked. A missing price shows as *not recorded*.

## Apps and plugins

Apps are grouped by what they are for:

- **Studios**: full apps for making music.
- **Instruments and plugins**: models you play, and plugins that generate, sample or transcribe.
- **Effects and amps**: neural amps and captures, tone transfer and other trained effects.
- **Utilities**: tools for one job, such as separation or mastering.
- **Singing and voice**: singing synthesis and voice conversion.
- **Engines and workflows**: backends and node editors that run models.

Being a DAW plugin is a format, not a purpose. Plugins are therefore a filter across every group, with the formats their makers state (VST3, AU, AAX, CLAP and others).

Each app says where its AI runs: **fully local**, **hybrid** (installed, but some or all of the AI runs in the maker's cloud) or **not stated**.

## Hardware

A device gets in when both hold:

- a trained model makes, changes or analyses music on it, or the device can't do its main job without one;
- a source documents that.

Arpeggiators, randomisers, rule-based accompaniment and conventional signal processing stay out, however capable. Devices that play neural captures of amps are in; amp simulations built only on circuit modelling are out.

There is one entry per product line, and none for single captures, presets or colours. Each page says:

- what its trained models do, and the source for it;
- where they run: on the device, on a connected phone or computer, or in the cloud;
- whether it takes models of your own;
- its status: on sale, pre-order, prototype, build-it-yourself or discontinued.

Facts carry a number that leads to their source: the page each comes from and, in a few words, what it says there. A fact read from a picture rather than from text says so. Pictures and videos are the maker's, with credit.

Where a model runs doesn't decide whether a device is listed. Music Intelligence doesn't test devices, so hardware has no rating.

## Datasets

**This section is being prepared.** Datasets, and what each model was trained on, are not on the site or in the open data yet. These are the rules they will follow.

Models learn from music somebody made. This part of the directory records which music, as far as the sources say. A dataset gets in when both hold:

- music AI is trained or tested on it, or it was made for that;
- a source documents it: its paper, its page, or independent research or reporting.

There is one entry per dataset. Versions share it, unless they differ enough to be used as separate datasets. A dataset that also serves as someone's benchmark has its results under [Benchmarks elsewhere](https://musicintelligence.xyz/benchmarks/elsewhere), and the two link to each other.

Each page says what is in the dataset, how much, what it is used for, who publishes it and how to get it: **open download**, **on request**, **private** or **withdrawn**.

### Where its music comes from

| Label | Meaning |
| --- | --- |
| **Licensed or made for it** | The music was made for the dataset, or licensed for it |
| **Open licences** | The music was published under open licences such as Creative Commons, or is in the public domain |
| **No documented permission** | Scraped or collected, with no permission from the rights holders on record |
| **Leaked or pirated** | Leaked, or copied past protection |
| **Not disclosed** | The publisher does not say |

Every label links to the source it rests on. Without one, the page says *not checked yet*. The label describes the music, not the dataset's own licence: a dataset can carry an open licence while the recordings in it do not. Neither is legal advice.

Datasets of scraped, leaked or pirated music are listed like any other, because they matter to how models are made. Listing one is not an endorsement. For leaked or pirated ones the directory links to papers, reporting and documentation, **never to the files**. It hosts no dataset's files.

### What a model was trained on

A model's page can say what it was trained on. First, what its maker says overall:

| Label | Meaning |
| --- | --- |
| **Disclosed** | The maker says what it was trained on |
| **Partly disclosed** | The maker names some of it, or describes it only in general terms |
| **Not disclosed** | The maker does not say |

A model without a label has not been checked yet, which says nothing about its maker. Then each dataset or other source of music, with how it is known:

| Level | Meaning |
| --- | --- |
| **Stated by the maker** | The model's maker says so itself |
| **Reported** | Found by independent research or reporting |
| **Alleged in a lawsuit** | Claimed in court, neither confirmed by the maker nor decided by a court |

Each claim links to its source. What a model was trained on never changes its ratings.

## Papers

**This section is being prepared.** Papers are not on the site or in the open data yet. These are the rules they will follow.

This is a selection, not an index of everything published. A paper gets in when both hold:

- music or sound is at the heart of it. Research on speech, or on audio in general that only mentions music, stays out;
- it introduces or studies something the directory lists, or it has a result worth knowing outside its own field.

There is one entry per paper, whatever its versions, linked to the paper's own page (arXiv, a DOI or its publisher). A model described in a paper keeps its own entry under Models, and the two link to each other.

Each page has:

- **one plain line** saying what it is about. Lists show this line and the authors, not the paper's title;
- **a summary** in our own plain words, never the abstract;
- **its main finding**, marked as what the authors report. Music Intelligence has not tested it, and it never counts as a [benchmark](/spec/suite) result;
- its authors, where they work, the day it was first published and, when its page says so, where it was accepted;
- the models, datasets and makers it is about, and its code, weights or examples when they can be reached.

A note says what a reader should weigh, such as authors who test their own product.

## How entries are kept honest

- **Nothing is guessed.** An unknown fact is left out or shown as *not stated*. This matters most for where AI runs and which model is inside, which makers often leave unsaid.
- **Every entry has a date**, the day it was last checked. Prices and release details carry their own.
- **Every save names its source**, and every change is public: what changed, who changed it, when and why. See [Corrections](/spec/catalog#corrections).
- **Anyone can suggest a correction** from the entry's own page.

The whole directory is open data under CC BY 4.0.
