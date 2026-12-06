import { useForm } from '@inertiajs/react';
import { CloudUpload, X } from 'lucide-react';
import type { FormEvent } from 'react';

import { Button } from './ui/Button';
import { Field, Input } from './ui/Form';

interface Props {
    open: boolean;
    action: string;
    placeholder: string;
    onClose: () => void;
}

export function DeployDialog({ open, action, placeholder, onClose }: Props) {
    const form = useForm({
        image: '',
        commit_sha: '',
        commit_message: '',
        branch: 'main',
    });

    if (!open) {
        return null;
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post(action, {
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                onClose();
            },
        });
    }

    return (
        <div className="fixed inset-0 z-50 flex items-start justify-center bg-zinc-900/30 px-4 py-20">
            <div className="w-full max-w-lg overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-xl">
                <div className="flex items-center justify-between border-b border-zinc-200 px-5 py-3.5">
                    <div className="flex items-center gap-2">
                        <CloudUpload className="size-4 text-zinc-500" />
                        <h2 className="text-[15px] font-medium text-zinc-900">Deploy an image</h2>
                    </div>
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Close"
                        className="flex size-7 items-center justify-center rounded-md text-zinc-400 hover:bg-zinc-100 hover:text-zinc-700"
                    >
                        <X className="size-4" />
                    </button>
                </div>

                <form onSubmit={submit} className="space-y-4 px-5 py-5">
                    <Field
                        label="Image"
                        htmlFor="image"
                        required
                        error={form.errors.image}
                        hint={`The registry must be reachable by the cluster, for example ${placeholder}`}
                    >
                        <Input
                            id="image"
                            value={form.data.image}
                            placeholder={placeholder}
                            invalid={Boolean(form.errors.image)}
                            onChange={(event) => form.setData('image', event.target.value)}
                            autoFocus
                        />
                    </Field>

                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="Commit SHA" htmlFor="commit_sha" error={form.errors.commit_sha}>
                            <Input
                                id="commit_sha"
                                value={form.data.commit_sha}
                                placeholder="Optional"
                                invalid={Boolean(form.errors.commit_sha)}
                                onChange={(event) => form.setData('commit_sha', event.target.value)}
                            />
                        </Field>

                        <Field label="Branch" htmlFor="branch" error={form.errors.branch}>
                            <Input
                                id="branch"
                                value={form.data.branch}
                                placeholder="main"
                                invalid={Boolean(form.errors.branch)}
                                onChange={(event) => form.setData('branch', event.target.value)}
                            />
                        </Field>
                    </div>

                    <Field label="Commit message" htmlFor="commit_message" error={form.errors.commit_message}>
                        <Input
                            id="commit_message"
                            value={form.data.commit_message}
                            placeholder="Optional"
                            invalid={Boolean(form.errors.commit_message)}
                            onChange={(event) => form.setData('commit_message', event.target.value)}
                        />
                    </Field>

                    <div className="flex justify-end gap-2 pt-1">
                        <Button type="button" variant="ghost" onClick={onClose} disabled={form.processing}>
                            Cancel
                        </Button>
                        <Button type="submit" disabled={form.processing}>
                            {form.processing ? 'Deploying…' : 'Deploy'}
                        </Button>
                    </div>
                </form>
            </div>
        </div>
    );
}
