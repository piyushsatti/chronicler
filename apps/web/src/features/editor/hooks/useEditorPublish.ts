import { useEffect, useRef } from 'react';
import { useMutation } from '@tanstack/react-query';
import { safeAppError } from '../../../errors/toAppError.js';
import { useMemberKeys } from '../../../hooks/useFencedMutation.js';
import { documentHref } from '../../../utils/documentHref.js';
import {
  createDocument,
  createQuest,
  editPublishedDocument,
  publishDocument,
  updateDocument,
  updateQuest,
  type EditorPublishResult,
} from '../adapters/editorMutations.js';
import {
  upsertEditorSummary,
  type SummaryRelations,
} from '../adapters/editorSummary.js';
import type { EditorLoadResult } from '../adapters/editorLoad.js';
import { schemaForType } from '../editorSchemas.js';
import { saveNewQuestPlaces } from '../adapters/editorPointcrawlOptionsAdapter.js';
import { FEATURE_CATEGORY, normalizeHexCode } from '../../../utils/hexCode.js';
import {
  parseQuestMetadata,
  parseSummaryRelations,
  schemaErrors,
} from '../editorValidation.js';
import type { EditorMeta, EditorMode, EditorTypeKey } from '../types.js';

const documentKinds = {
  codex: 'codex_entry',
  summary: 'summary',
  guide: 'rule',
  ruling: 'rule',
  'dm-table': 'community',
  'hall-of-fame': 'community',
  demo: 'codex_entry',
} satisfies Record<Exclude<EditorTypeKey, 'quest'>, string>;

/** The quest description the API requires ("Quest brief required."); null when fine.
 *  Pass `body` only when the form can edit it. */
type PlaceLink = { pointcrawlNodeId: string; role: string };
/** Order-free identity of a set of places, to tell whether the list changed. */
function placeKey(links: readonly PlaceLink[]): string {
  return links
    .map((link) => `${link.pointcrawlNodeId}:${link.role}`)
    .sort()
    .join('|');
}

export function editorBodyError(typeKey: EditorTypeKey, body?: string): string | null {
  return typeKey === 'quest' && body !== undefined && body.trim() === ''
    ? 'Describe the quest for players'
    : null;
}

/** The form has a missing title, a field error or an empty quest description: show
 *  the field hints, never call the API. */
export function editorFormInvalid(
  typeKey: EditorTypeKey,
  mode: EditorMode,
  meta: EditorMeta,
  body?: string,
): boolean {
  const title = typeof meta.title === 'string' ? meta.title.trim() : '';
  return (
    !title ||
    editorBodyError(typeKey, body) !== null ||
    Object.keys(schemaErrors(schemaForType(typeKey, meta, {}, mode), meta)).length > 0
  );
}

export function useEditorPublish({
  typeKey,
  mode,
  initial,
  meta,
  body,
  category,
  admit = () => true,
  scopeKey = initial.recordId,
  memberId = null,
  onInvalidTitle,
  onSuccess,
}: {
  typeKey: EditorTypeKey;
  mode: EditorMode;
  initial: EditorLoadResult;
  meta: EditorMeta;
  body: string;
  category?: string;
  admit?: () => boolean;
  scopeKey?: string;
  /** The signed-in member; replay keys are dropped when it changes (decision web/003). */
  memberId?: string | null;
  onInvalidTitle: () => void;
  onSuccess: (result: EditorPublishResult, publish?: boolean) => void;
}) {
  // Keep a successful create/update token if the subsequent publish fails.
  const persisted = useRef<{
    scopeKey: string;
    baseVersion: number | null;
    input: string;
    body: string | null;
    category: string | null;
    hex: string | null;
    summaryRelations: SummaryRelations | null;
    result: EditorPublishResult;
  } | null>(null);
  const writing = useRef(false);
  const currentAdmission = useRef({ admit, scopeKey });
  currentAdmission.current = { admit, scopeKey };
  // Keys stay with the member across a token refresh and drop when the member
  // changes (decision web/003). Each step of a save has its own key.
  const replayKeys = useMemberKeys(memberId);
  const replayKey = (operation: string, input: unknown) =>
    replayKeys.keyFor(JSON.stringify([operation, scopeKey, input]));
  // A succeeded request's key is retired so a later return to the same input writes again.
  const retireReplayKey = (operation: string, input: unknown) => {
    replayKeys.release(JSON.stringify([operation, scopeKey, input]));
  };
  // Places the server acknowledged for the loaded quest, which may differ from `initial`
  // when the quest update after them failed.
  const acknowledgedPlaces = useRef<{
    scopeKey: string;
    updatedAt: string;
    places: PlaceLink[];
  } | null>(null);
  // The quest a new-mode save created, so a retry after its places failed never creates another.
  const createdQuest = useRef<{
    scopeKey: string;
    input: string;
    result: EditorPublishResult;
  } | null>(null);
  const mutation = useMutation({
    mutationFn: async (shouldPublish: boolean | undefined) => {
      if (writing.current)
        throw safeAppError('A save is already in progress.', 'editor:save');
      writing.current = true;
      try {
        if (
          currentAdmission.current.scopeKey !== scopeKey ||
          !currentAdmission.current.admit()
        )
          throw safeAppError(
            'Reload to check your current permissions and revision.',
            'editor:save',
          );
        const publish = shouldPublish !== false;
        const title = typeof meta.title === 'string' ? meta.title.trim() : '';
        // Callers check `editorFormInvalid` first, so this guard only catches a direct call.
        if (
          editorFormInvalid(typeKey, mode, meta, initial.canEditBody ? body : undefined)
        ) {
          onInvalidTitle();
          throw safeAppError(
            !title ? 'Title is required' : 'Check the highlighted properties.',
            'editor:save',
          );
        }
        if (!initial.canEditMetadata)
          throw safeAppError(
            'You cannot edit this record. Reload to check your current permissions.',
            'editor:save',
          );
        const bodyChanged =
          body !== initial.body && !(initial.body === null && body === '');
        if (bodyChanged && !initial.canEditBody)
          throw safeAppError(
            'The complete body is unavailable. Reload before replacing it.',
            'editor:save',
          );
        if (typeKey === 'quest') {
          const values = parseQuestMetadata(meta);
          if (!values.success)
            throw safeAppError('Check the highlighted properties.', 'editor:save');
          const v = values.data;
          const payload = {
            title,
            durationHours: v.durationHours,
            slotsMax: v.slotsMax,
            kinds: v.kinds,
            regionIds: v.regions,
            genres: v.genres,
            tags: v.tags,
            apl: typeof v.apl === 'number' ? v.apl : null,
            signupType: v.signupType,
            additionalInfo: v.additionalInfo ?? null,
            voiceChannelId: v.voiceChannelId || null,
          };
          let result: EditorPublishResult;
          if (mode === 'edit') {
            if (!initial.updatedAt)
              throw safeAppError(
                'Quest is missing an update token. Reload and try again.',
                'editor:save',
              );
            // Meta without these keys (a draft saved by an older build) leaves them untouched.
            const savedArcId =
              typeof initial.meta.arcId === 'string' ? initial.meta.arcId : '';
            const arcChanged = typeof v.arcId === 'string' && v.arcId !== savedArcId;
            const places = v.pointcrawlLinks ?? null;
            const acknowledged =
              acknowledgedPlaces.current?.scopeKey === scopeKey &&
              acknowledgedPlaces.current.updatedAt === initial.updatedAt
                ? acknowledgedPlaces.current.places
                : null;
            const savedPlaces =
              acknowledged ??
              (Array.isArray(initial.meta.pointcrawlLinks)
                ? (initial.meta.pointcrawlLinks as PlaceLink[])
                : []);
            // Places need no update token, so they save first; a failed quest save then
            // retries the same places harmlessly.
            if (places && placeKey(places) !== placeKey(savedPlaces)) {
              const placesInput = [initial.recordId, places];
              try {
                await saveNewQuestPlaces(
                  initial.recordId,
                  places,
                  replayKey('quest-update-places', placesInput),
                );
                retireReplayKey('quest-update-places', placesInput);
                acknowledgedPlaces.current = {
                  scopeKey,
                  updatedAt: initial.updatedAt,
                  places,
                };
              } catch {
                throw safeAppError(
                  'The expected destinations were not saved, and the quest was not changed. Save again to retry.',
                  'editor:quest:places',
                );
              }
            }
            const input = {
              ...payload,
              ...(arcChanged ? { arcId: v.arcId || null } : {}),
              ...(v.scheduledAt !== initial.meta.scheduledAt
                ? { scheduledAt: v.scheduledAt }
                : {}),
              ...(bodyChanged ? { briefBody: body } : {}),
            };
            result = await updateQuest(
              initial.recordId,
              input,
              initial.updatedAt,
              replayKey('quest-update', [input, initial.updatedAt]),
            );
            retireReplayKey('quest-update', [input, initial.updatedAt]);
          } else {
            const input = {
              ...payload,
              scheduledAt: v.scheduledAt,
              briefBody: body,
              ...(v.arcId ? { arcId: v.arcId } : {}),
            };
            const inputSignature = JSON.stringify(input);
            const created =
              createdQuest.current?.scopeKey === scopeKey ? createdQuest.current : null;
            if (created) {
              if (created.input !== inputSignature)
                throw safeAppError(
                  'The quest was already created. Open it to make further changes.',
                  'editor:quest:places',
                );
              result = created.result;
            } else {
              result = await createQuest(input, replayKey('quest-create', input));
              retireReplayKey('quest-create', input);
              createdQuest.current = { scopeKey, input: inputSignature, result };
            }
            const places = v.pointcrawlLinks ?? [];
            if (places.length > 0) {
              try {
                await saveNewQuestPlaces(
                  result.id,
                  places,
                  replayKey('quest-create-places', [result.id, places]),
                );
              } catch {
                // Saving again reuses the created quest, so it retries only the places.
                throw safeAppError(
                  'The quest was created, but its expected destinations were not saved. Save again to retry them.',
                  'editor:quest:places',
                );
              }
            }
          }
          return { ...result, originScope: scopeKey };
        }
        const kind = documentKinds[typeKey];
        const rawCategory =
          mode === 'edit'
            ? typeof meta.category === 'string'
              ? meta.category
              : typeof initial.meta.category === 'string'
                ? initial.meta.category
                : null
            : typeof meta.category === 'string'
              ? meta.category
              : (category ??
                (typeKey === 'guide' || typeKey === 'ruling'
                  ? typeKey
                  : typeKey === 'dm-table'
                    ? 'dm_table'
                    : typeKey === 'hall-of-fame'
                      ? 'hall_of_fame'
                      : null));
        // A guide's group is free text; blank files it under "General" as plain "guide".
        const docCategory =
          typeKey === 'guide' ? rawCategory?.trim() || 'guide' : rawCategory;
        // A Feature carries its map hex in frontmatter; other entries keep theirs untouched.
        const hex =
          typeKey === 'codex' && docCategory === FEATURE_CATEGORY
            ? normalizeHexCode(meta.hex)
            : null;
        const sourceSummary = typeKey === 'summary' ? initial.summary?.authoring : null;
        let summaryRelations: SummaryRelations | null = null;
        if (
          sourceSummary?.complete &&
          (sourceSummary.questIds.length > 0 ||
            (Array.isArray(meta.questIds) && meta.questIds.length > 0))
        ) {
          const parsed = parseSummaryRelations(meta);
          if (!parsed.success)
            throw safeAppError(
              'Choose at least one Quest and a valid character.',
              'editor:summary',
            );
          summaryRelations = parsed.data;
        }
        const inputSignature = JSON.stringify([
          title,
          body,
          kind,
          docCategory,
          summaryRelations,
          hex,
        ]);
        const previous =
          persisted.current?.scopeKey === scopeKey &&
          (initial.documentVersion === persisted.current.baseVersion ||
            initial.documentVersion === persisted.current.result.version)
            ? persisted.current
            : null;
        const documentId = previous?.result.id ?? initial.documentId;
        const version = previous?.result.version ?? initial.documentVersion;
        const acknowledgedBody = previous?.body ?? initial.body;
        const acknowledgedCategory = previous
          ? previous.category
          : typeof initial.meta.category === 'string'
            ? typeKey === 'guide'
              ? initial.meta.category.trim() || 'guide'
              : initial.meta.category
            : null;
        const previousHex = previous
          ? previous.hex
          : normalizeHexCode(initial.frontmatter.hex) || null;
        const acknowledgedBodyChanged =
          body !== acknowledgedBody && !(acknowledgedBody === null && body === '');
        const acknowledgedRelations =
          previous?.summaryRelations ??
          (sourceSummary
            ? {
                questIds: sourceSummary.questIds,
                characterId: sourceSummary.characterId,
              }
            : null);
        const relationsChanged =
          summaryRelations !== null &&
          JSON.stringify(summaryRelations) !== JSON.stringify(acknowledgedRelations);
        if (relationsChanged && !initial.canEditBody)
          throw safeAppError(
            'Reload with complete summary access before changing Quest links.',
            'editor:summary',
          );
        let saved: EditorPublishResult;
        if (previous?.input === inputSignature) {
          saved = previous.result;
        } else if (
          summaryRelations &&
          (!documentId || acknowledgedBodyChanged || relationsChanged)
        ) {
          if (!initial.canEditBody || (documentId && initial.body === null))
            throw safeAppError(
              'The complete summary is unavailable. Reload before replacing it.',
              'editor:summary',
            );
          if (documentId && version == null)
            throw safeAppError(
              'Summary is missing a revision. Reload and try again.',
              'editor:summary',
            );
          const input = {
            ...summaryRelations,
            ...(documentId && version !== null
              ? { documentId, expectedRevision: version }
              : {}),
            title,
            body,
            visibility: initial.visibility,
            frontmatter: initial.frontmatter,
          };
          saved = await upsertEditorSummary(
            input,
            replayKey('quest-summary-upsert', input),
          );
        } else if (documentId) {
          if (version == null)
            throw safeAppError(
              'Document is missing a revision. Reload and try again.',
              'editor:save',
            );
          const input = {
            title,
            kind,
            ...(docCategory !== acknowledgedCategory ? { category: docCategory } : {}),
            ...(hex !== null && hex !== previousHex
              ? { frontmatter: { ...initial.frontmatter, hex } }
              : {}),
            expectedRevision: version,
            ...(acknowledgedBodyChanged && initial.canEditBody ? { body } : {}),
          };
          saved = initial.briefPublished
            ? await editPublishedDocument(
                { ...input, documentId },
                replayKey('document-published-edit', [documentId, input]),
              )
            : await updateDocument(
                documentId,
                input,
                replayKey('document-update', [documentId, input]),
              );
        } else {
          const input = {
            title,
            body,
            kind,
            category: docCategory,
            visibility: 'public',
            ...(hex !== null ? { frontmatter: { hex } } : {}),
          };
          saved = await createDocument(input, replayKey('document-create', input));
        }
        persisted.current = {
          scopeKey,
          baseVersion: initial.documentVersion,
          input: inputSignature,
          body: initial.canEditBody ? body : null,
          category: docCategory,
          hex,
          summaryRelations,
          result: saved,
        };
        if (publish && !initial.briefPublished) {
          if (
            currentAdmission.current.scopeKey !== scopeKey ||
            !currentAdmission.current.admit()
          )
            throw safeAppError(
              'Your session or record changed. Reload before publishing the saved draft.',
              'editor:save',
            );
          if (saved.version == null)
            throw safeAppError(
              'Saved document is missing a revision. Reload and try again.',
              'editor:save',
            );
          const published = await publishDocument(
            saved.id,
            saved.version,
            replayKey('document-publish', [saved.id, saved.version]),
          );
          saved = { ...saved, ...published };
          persisted.current = {
            scopeKey,
            baseVersion: initial.documentVersion,
            input: inputSignature,
            body: initial.canEditBody ? body : null,
            category: docCategory,
            hex,
            summaryRelations,
            result: saved,
          };
        }
        return {
          ...saved,
          originScope: scopeKey,
          redirectPath:
            documentHref({
              kind,
              category: docCategory,
              slug: saved.slug ?? String(meta.slug ?? initial.redirectHint ?? ''),
            }) ?? saved.redirectPath,
        };
      } finally {
        writing.current = false;
      }
    },
  });
  const handledAt = useRef(0);
  useEffect(() => {
    if (
      !mutation.isSuccess ||
      !mutation.data ||
      mutation.submittedAt === handledAt.current
    )
      return;
    handledAt.current = mutation.submittedAt;
    if (mutation.data.originScope === scopeKey && admit())
      onSuccess(mutation.data, mutation.variables !== false);
  }, [
    mutation.isSuccess,
    mutation.data,
    mutation.submittedAt,
    mutation.variables,
    scopeKey,
    admit,
    onSuccess,
  ]);
  return {
    ...mutation,
    /** A reset form starts a new quest, which must not reuse the one created before. */
    forgetCreatedQuest: () => {
      createdQuest.current = null;
    },
  };
}
