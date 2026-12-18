---
title: The directory
description: What the directory of models, makers, services, apps and hardware lists, what gets in, and how each entry is checked.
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

The question that sorts a product is **how you get it**: you open a service, install an app and plug in a device. One product can have more than one entry when it comes in more than one form. A pedal and its plugin are two entries, linked to each other.

A model is kept apart from the places that offer it. If a product has a model of its own, the model gets an entry under Models when it is named and documented, and the product's entry points to it.

## What gets in

An entry belongs in the directory when:

- **music or sound is at the heart of it**: it makes, edits or understands music or audio;
- **a trained model does that work**, or it is a library or product made for running or building on such models;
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

## How entries are kept honest

- **Nothing is guessed.** An unknown fact is left out or shown as *not stated*. This matters most for where AI runs and which model is inside, which makers often leave unsaid.
- **Every entry has a date**, the day it was last checked. Prices and release details carry their own.
- **Every save names its source**, and every change is public: what changed, who changed it, when and why. See [Corrections](/spec/catalog#corrections).
- **Anyone can suggest a correction** from the entry's own page.

The whole directory is open data under CC BY 4.0.
